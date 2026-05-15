require "net/http"
require "json"
require "uri"

module Gretl
  BASE = "http://127.0.0.1:27892"

  module_function

  def _daemon_running?
    uri = URI("#{BASE}/health")
    Net::HTTP.get_response(uri).is_a?(Net::HTTPSuccess)
  rescue
    false
  end

  def _ensure_daemon
    return if _daemon_running?
    gr = `which gr 2>/dev/null`.strip
    raise "Gretl daemon is not running and `gr` was not found on PATH.\nInstall with: npm install -g @gretl/cli  then run: gr daemon start" if gr.empty?
    spawn(gr, "daemon", "start", out: File::NULL, err: File::NULL)
    25.times do
      sleep 0.2
      return if _daemon_running?
    end
    raise "Gretl daemon did not start in time. Run: gr daemon start"
  end

  PortInfo = Struct.new(
    :port, :name, :active, :pid, :process,
    :has_command, :group, :is_docker, :links,
    keyword_init: true
  ) do
    def running? = active
    def stopped? = !active
    def to_s = "#<PortInfo #{name.inspect} :#{port} #{active ? "running" : "stopped"}>"
  end

  module_function

  def _request(method, path)
    _ensure_daemon
    uri = URI("#{BASE}#{path}")
    http = Net::HTTP.new(uri.host, uri.port)
    http.open_timeout = 5
    http.read_timeout = 5
    req = case method
          when :get    then Net::HTTP::Get.new(uri)
          when :post   then Net::HTTP::Post.new(uri)
          when :delete then Net::HTTP::Delete.new(uri)
          end
    res = http.request(req)
    JSON.parse(res.body, symbolize_names: true)
  rescue Errno::ECONNREFUSED => e
    raise "Cannot connect to Gretl daemon: #{e}"
  end

  def _fetch_ports
    _request(:get, "/ports").map { |d| PortInfo.new(**d.slice(*PortInfo.members)) }
  end

  def _resolve(query)
    all = _fetch_ports
    if query.match?(/\A\d+\z/)
      exact = all.select { |p| p.port == query.to_i }
      return exact unless exact.empty?
    end
    q = query.downcase
    all.select { |p| p.name.downcase.include?(q) }
  end

  class Client
    def ports = Gretl._fetch_ports
    def port(query) = Gretl._resolve(query)
    def active = Gretl._fetch_ports.select(&:active)
    def inactive = Gretl._fetch_ports.reject(&:active)

    def start(query)
      matches = Gretl._resolve(query)
      raise ArgumentError, "No port found matching #{query.inspect}" if matches.empty?
      matches.each do |p|
        Gretl._request(:post, "/ports/#{p.port}/start") if !p.active && p.has_command
      end
      matches
    end

    def stop(query)
      matches = Gretl._resolve(query)
      raise ArgumentError, "No port found matching #{query.inspect}" if matches.empty?
      matches.each do |p|
        Gretl._request(:post, "/ports/#{p.port}/stop") if p.active
      end
      matches
    end

    def start_group(group)
      matches = Gretl._fetch_ports.select { |p| p.group&.downcase == group.downcase }
      raise ArgumentError, "No ports found in group #{group.inspect}" if matches.empty?
      matches.each { |p| Gretl._request(:post, "/ports/#{p.port}/start") if !p.active && p.has_command }
      matches
    end

    def stop_group(group)
      matches = Gretl._fetch_ports.select { |p| p.group&.downcase == group.downcase }
      raise ArgumentError, "No ports found in group #{group.inspect}" if matches.empty?
      matches.each { |p| Gretl._request(:post, "/ports/#{p.port}/stop") if p.active }
      matches
    end

    def status_group(group)
      matches = Gretl._fetch_ports.select { |p| p.group&.downcase == group.downcase }
      raise ArgumentError, "No ports found in group #{group.inspect}" if matches.empty?
      matches
    end

    def remove(query)
      matches = Gretl._resolve(query)
      raise ArgumentError, "No port found matching #{query.inspect}" if matches.empty?
      matches.each { |p| Gretl._request(:delete, "/ports/#{p.port}") }
      matches
    end

    def wait_for_active(query, timeout: 30, interval: 0.5)
      deadline = Time.now + timeout
      while Time.now < deadline
        Gretl._resolve(query).each { |p| return p if p.active }
        sleep interval
      end
      raise "Port matching #{query.inspect} did not become active within #{timeout}s"
    end

    def add(port, name: nil, cmd: nil, group: nil, cwd: nil)
      Gretl._ensure_daemon
      uri = URI("#{Gretl::BASE}/ports")
      body = { port: port }
      body[:name]  = name  if name
      body[:cmd]   = cmd   if cmd
      body[:group] = group if group
      body[:cwd]   = cwd   if cwd
      http = Net::HTTP.new(uri.host, uri.port)
      req = Net::HTTP::Post.new(uri, "Content-Type" => "application/json")
      req.body = body.to_json
      res = http.request(req)
      data = JSON.parse(res.body, symbolize_names: true)
      Gretl::PortInfo.new(**data.slice(*Gretl::PortInfo.members))
    end

    def wait_for_inactive(query, timeout: 30, interval: 0.5)
      deadline = Time.now + timeout
      while Time.now < deadline
        Gretl._resolve(query).each { |p| return p if p.stopped? }
        sleep interval
      end
      raise "Port matching #{query.inspect} did not become inactive within #{timeout}s"
    end
  end

  # Default client
  PA = Client.new
end
