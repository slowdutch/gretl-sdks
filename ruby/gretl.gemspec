Gem::Specification.new do |s|
  s.name        = "gretl"
  s.version     = "1.0.4"
  s.summary     = "Ruby SDK for Gretl — control local services by name or port number"
  s.authors     = ["Gretl"]
  s.email       = ["info@gretl.dev"]
  s.license     = "MIT"
  s.files       = Dir["lib/**/*.rb"]
  s.homepage    = "https://gretl.dev"
  s.metadata    = { "source_code_uri" => "https://github.com/slowdutch/Gretl" }
  s.required_ruby_version = ">= 2.7"
end
