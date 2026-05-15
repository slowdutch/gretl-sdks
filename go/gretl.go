// Package gretl provides a Go client for the Gretl REST API.
// The daemon is started automatically if it is not already running.
//
// Usage:
//
//	client := gretl.New()
//	ports, _ := client.Ports()
//	client.Start("jobs")
package gretl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const base = "http://127.0.0.1:27892"

// PortInfo represents a monitored port.
type PortInfo struct {
	Port       uint16  `json:"port"`
	Name       string  `json:"name"`
	Active     bool    `json:"active"`
	PID        *uint32 `json:"pid"`
	Process    *string `json:"process"`
	HasCommand bool    `json:"has_command"`
	Group      *string `json:"group"`
	IsDocker   bool    `json:"is_docker"`
	Links      []uint16 `json:"links"`
}

// Client talks to the Gretl HTTP API.
type Client struct {
	http    *http.Client
	baseURL string
}

// New returns a Client pointed at the default localhost Gretl instance.
func New() *Client {
	return &Client{
		http:    &http.Client{Timeout: 5 * time.Second},
		baseURL: base,
	}
}

// NewWithBase returns a Client pointed at a custom base URL.
func NewWithBase(baseURL string) *Client {
	return &Client{http: &http.Client{Timeout: 5 * time.Second}, baseURL: baseURL}
}

func (c *Client) ensureDaemon() error {
	resp, err := c.http.Get(c.baseURL + "/health")
	if err == nil && resp.StatusCode == 200 {
		resp.Body.Close()
		return nil
	}
	gr, err := exec.LookPath("gr")
	if err != nil {
		return fmt.Errorf("Gretl daemon is not running and `gr` was not found on PATH.\nInstall with: npm install -g @gretl/cli  then run: gr daemon start")
	}
	cmd := exec.Command(gr, "daemon", "start")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start Gretl daemon: %w", err)
	}
	for i := 0; i < 25; i++ {
		time.Sleep(200 * time.Millisecond)
		resp, err := c.http.Get(c.baseURL + "/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return nil
		}
	}
	return fmt.Errorf("Gretl daemon did not start in time. Run: gr daemon start")
}

func (c *Client) get(path string, out any) error {
	if err := c.ensureDaemon(); err != nil {
		return err
	}
	resp, err := c.http.Get(c.baseURL + path)
	if err != nil {
		return fmt.Errorf("cannot connect to Gretl: %w", err)
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) post(path string) error {
	if err := c.ensureDaemon(); err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodPost, c.baseURL+path, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot connect to Gretl: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var body map[string]string
		json.NewDecoder(resp.Body).Decode(&body)
		return fmt.Errorf("API error: %s", body["error"])
	}
	return nil
}

func (c *Client) delete(path string) error {
	req, _ := http.NewRequest(http.MethodDelete, c.baseURL+path, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot connect to Gretl: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var body map[string]string
		json.NewDecoder(resp.Body).Decode(&body)
		return fmt.Errorf("API error: %s", body["error"])
	}
	return nil
}

// resolve finds ports matching a name substring or exact port number.
func resolve(ports []PortInfo, query string) []PortInfo {
	if n, err := strconv.ParseUint(query, 10, 16); err == nil {
		for _, p := range ports {
			if p.Port == uint16(n) {
				return []PortInfo{p}
			}
		}
	}
	q := strings.ToLower(query)
	var out []PortInfo
	for _, p := range ports {
		if strings.Contains(strings.ToLower(p.Name), q) {
			out = append(out, p)
		}
	}
	return out
}

// Ports returns all monitored ports.
func (c *Client) Ports() ([]PortInfo, error) {
	var ports []PortInfo
	return ports, c.get("/ports", &ports)
}

// Port finds ports matching a name substring or exact port number.
func (c *Client) Port(query string) ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	return resolve(all, query), nil
}

// Active returns all currently running ports.
func (c *Client) Active() ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	var out []PortInfo
	for _, p := range all {
		if p.Active {
			out = append(out, p)
		}
	}
	return out, nil
}

// Inactive returns all stopped ports.
func (c *Client) Inactive() ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	var out []PortInfo
	for _, p := range all {
		if !p.Active {
			out = append(out, p)
		}
	}
	return out, nil
}

// Start starts service(s) matching query (name substring or port number).
func (c *Client) Start(query string) ([]PortInfo, error) {
	matches, err := c.Port(query)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no port found matching %q", query)
	}
	for _, p := range matches {
		if !p.Active && p.HasCommand {
			if err := c.post(fmt.Sprintf("/ports/%d/start", p.Port)); err != nil {
				return matches, err
			}
		}
	}
	return matches, nil
}

// Stop stops service(s) matching query.
func (c *Client) Stop(query string) ([]PortInfo, error) {
	matches, err := c.Port(query)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no port found matching %q", query)
	}
	for _, p := range matches {
		if p.Active {
			if err := c.post(fmt.Sprintf("/ports/%d/stop", p.Port)); err != nil {
				return matches, err
			}
		}
	}
	return matches, nil
}

// Remove removes port(s) from monitoring.
func (c *Client) Remove(query string) ([]PortInfo, error) {
	matches, err := c.Port(query)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no port found matching %q", query)
	}
	for _, p := range matches {
		if err := c.delete(fmt.Sprintf("/ports/%d", p.Port)); err != nil {
			return matches, err
		}
	}
	return matches, nil
}

// resolveGroup finds all ports belonging to a group (case-insensitive exact match).
func resolveGroup(ports []PortInfo, group string) []PortInfo {
	g := strings.ToLower(group)
	var out []PortInfo
	for _, p := range ports {
		if p.Group != nil && strings.ToLower(*p.Group) == g {
			out = append(out, p)
		}
	}
	return out
}

// StartGroup starts all ports in a group.
func (c *Client) StartGroup(group string) ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	matches := resolveGroup(all, group)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no ports found in group %q", group)
	}
	for _, p := range matches {
		if !p.Active && p.HasCommand {
			if err := c.post(fmt.Sprintf("/ports/%d/start", p.Port)); err != nil {
				return matches, err
			}
		}
	}
	return matches, nil
}

// StopGroup stops all ports in a group.
func (c *Client) StopGroup(group string) ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	matches := resolveGroup(all, group)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no ports found in group %q", group)
	}
	for _, p := range matches {
		if p.Active {
			if err := c.post(fmt.Sprintf("/ports/%d/stop", p.Port)); err != nil {
				return matches, err
			}
		}
	}
	return matches, nil
}

// StatusGroup returns all ports in a group.
func (c *Client) StatusGroup(group string) ([]PortInfo, error) {
	all, err := c.Ports()
	if err != nil {
		return nil, err
	}
	matches := resolveGroup(all, group)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no ports found in group %q", group)
	}
	return matches, nil
}

// WaitForActive blocks until a matching port becomes active or timeout elapses.
func (c *Client) WaitForActive(query string, timeout time.Duration) (PortInfo, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		matches, err := c.Port(query)
		if err != nil {
			return PortInfo{}, err
		}
		for _, p := range matches {
			if p.Active {
				return p, nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return PortInfo{}, fmt.Errorf("port matching %q did not become active within %s", query, timeout)
}

// AddOptions configures a port registration.
type AddOptions struct {
	Name  string
	Cmd   string
	Group string
	Cwd   string
}

// Add registers a port with Gretl (creates or updates the config entry).
func (c *Client) Add(port uint16, opts AddOptions) (PortInfo, error) {
	if err := c.ensureDaemon(); err != nil {
		return PortInfo{}, err
	}
	body := map[string]any{"port": port}
	if opts.Name != "" { body["name"] = opts.Name }
	if opts.Cmd != "" { body["cmd"] = opts.Cmd }
	if opts.Group != "" { body["group"] = opts.Group }
	if opts.Cwd != "" { body["cwd"] = opts.Cwd }
	b, _ := json.Marshal(body)
	resp, err := c.http.Post(c.baseURL+"/ports", "application/json", bytes.NewReader(b))
	if err != nil {
		return PortInfo{}, fmt.Errorf("cannot connect to Gretl: %w", err)
	}
	defer resp.Body.Close()
	var p PortInfo
	return p, json.NewDecoder(resp.Body).Decode(&p)
}

// WaitForInactive blocks until a matching port becomes inactive or timeout elapses.
func (c *Client) WaitForInactive(query string, timeout time.Duration) (PortInfo, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		matches, err := c.Port(query)
		if err != nil {
			return PortInfo{}, err
		}
		for _, p := range matches {
			if !p.Active {
				return p, nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return PortInfo{}, fmt.Errorf("port matching %q did not become inactive within %s", query, timeout)
}
