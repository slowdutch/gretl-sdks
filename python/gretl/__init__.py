"""Gretl Python SDK — control local services by name or port number."""

from __future__ import annotations
import urllib.request
import urllib.error
import json
import time
import shutil
import subprocess
from typing import Optional


BASE = "http://127.0.0.1:27892"


def _daemon_running() -> bool:
    try:
        with urllib.request.urlopen(f"{BASE}/health", timeout=1) as r:
            return r.status == 200
    except Exception:
        return False


def _ensure_daemon() -> None:
    if _daemon_running():
        return
    gr = shutil.which("gr")
    if not gr:
        raise ConnectionError(
            "Gretl daemon is not running and `gr` was not found on PATH.\n"
            "Install with: npm install -g @gretl/cli  then run: gr daemon start"
        )
    subprocess.Popen(
        [gr, "daemon", "start"],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    for _ in range(25):
        time.sleep(0.2)
        if _daemon_running():
            return
    raise ConnectionError("Gretl daemon did not start in time. Run: gr daemon start")


class PortInfo:
    def __init__(self, data: dict):
        self.port: int = data["port"]
        self.name: str = data["name"]
        self.active: bool = data["active"]
        self.pid: Optional[int] = data.get("pid")
        self.process: Optional[str] = data.get("process")
        self.has_command: bool = data.get("has_command", False)
        self.group: Optional[str] = data.get("group")
        self.is_docker: bool = data.get("is_docker", False)
        self.links: list[int] = data.get("links", [])

    def __repr__(self):
        status = "running" if self.active else "stopped"
        return f"<PortInfo {self.name!r} :{self.port} {status}>"


def _request(method: str, path: str) -> dict:
    _ensure_daemon()
    req = urllib.request.Request(f"{BASE}{path}", method=method)
    try:
        with urllib.request.urlopen(req, timeout=5) as r:
            return json.loads(r.read())
    except urllib.error.URLError as e:
        raise ConnectionError(f"Cannot connect to Gretl daemon: {e}")


def _get_ports() -> list[PortInfo]:
    return [PortInfo(p) for p in _request("GET", "/ports")]


def _resolve_group(group: str) -> list[PortInfo]:
    ports = _get_ports()
    g = group.lower()
    return [p for p in ports if p.group and p.group.lower() == g]


def _resolve(query: str) -> list[PortInfo]:
    ports = _get_ports()
    if query.isdigit():
        exact = [p for p in ports if p.port == int(query)]
        if exact:
            return exact
    q = query.lower()
    return [p for p in ports if q in p.name.lower()]


class GretlClient:
    """Client for the Gretl REST API."""

    def ports(self) -> list[PortInfo]:
        """Return all monitored ports."""
        return _get_ports()

    def port(self, query: str) -> list[PortInfo]:
        """Find ports matching a name substring or exact port number."""
        return _resolve(query)

    def active(self) -> list[PortInfo]:
        """Return all currently running ports."""
        return [p for p in _get_ports() if p.active]

    def inactive(self) -> list[PortInfo]:
        """Return all stopped ports."""
        return [p for p in _get_ports() if not p.active]

    def start(self, query: str) -> list[PortInfo]:
        """Start service(s) matching query. Returns the affected ports."""
        matches = _resolve(query)
        if not matches:
            raise ValueError(f"No port found matching {query!r}")
        for p in matches:
            if not p.active and p.has_command:
                _request("POST", f"/ports/{p.port}/start")
        return matches

    def stop(self, query: str) -> list[PortInfo]:
        """Stop service(s) matching query. Returns the affected ports."""
        matches = _resolve(query)
        if not matches:
            raise ValueError(f"No port found matching {query!r}")
        for p in matches:
            if p.active:
                _request("POST", f"/ports/{p.port}/stop")
        return matches

    def remove(self, query: str) -> list[PortInfo]:
        """Remove port(s) from monitoring."""
        matches = _resolve(query)
        if not matches:
            raise ValueError(f"No port found matching {query!r}")
        for p in matches:
            _request("DELETE", f"/ports/{p.port}")
        return matches

    def start_group(self, group: str) -> list[PortInfo]:
        """Start all ports in a group."""
        matches = _resolve_group(group)
        if not matches:
            raise ValueError(f"No ports found in group {group!r}")
        for p in matches:
            if not p.active and p.has_command:
                _request("POST", f"/ports/{p.port}/start")
        return matches

    def stop_group(self, group: str) -> list[PortInfo]:
        """Stop all ports in a group."""
        matches = _resolve_group(group)
        if not matches:
            raise ValueError(f"No ports found in group {group!r}")
        for p in matches:
            if p.active:
                _request("POST", f"/ports/{p.port}/stop")
        return matches

    def status_group(self, group: str) -> list[PortInfo]:
        """Return all ports in a group."""
        matches = _resolve_group(group)
        if not matches:
            raise ValueError(f"No ports found in group {group!r}")
        return matches

    def wait_for_active(self, query: str, timeout: float = 30, interval: float = 0.5) -> PortInfo:
        """Block until the first matching port becomes active."""
        deadline = time.time() + timeout
        while time.time() < deadline:
            matches = _resolve(query)
            for p in matches:
                if p.active:
                    return p
            time.sleep(interval)
        raise TimeoutError(f"Port matching {query!r} did not become active within {timeout}s")

    def add(self, port: int, *, name: str | None = None, cmd: str | None = None, group: str | None = None, cwd: str | None = None) -> PortInfo:
        """Register a port with Gretl (creates or updates)."""
        _ensure_daemon()
        body: dict = {"port": port}
        if name is not None: body["name"] = name
        if cmd is not None: body["cmd"] = cmd
        if group is not None: body["group"] = group
        if cwd is not None: body["cwd"] = cwd
        data = json.dumps(body).encode()
        req = urllib.request.Request(f"{BASE}/ports", data=data, method="POST",
                                     headers={"Content-Type": "application/json"})
        try:
            with urllib.request.urlopen(req, timeout=5) as r:
                return PortInfo(json.loads(r.read()))
        except urllib.error.URLError as e:
            raise ConnectionError(f"Cannot connect to Gretl daemon: {e}")

    def wait_for_inactive(self, query: str, timeout: float = 30, interval: float = 0.5) -> PortInfo:
        """Block until the first matching port becomes inactive."""
        deadline = time.time() + timeout
        while time.time() < deadline:
            matches = _resolve(query)
            for p in matches:
                if not p.active:
                    return p
            time.sleep(interval)
        raise TimeoutError(f"Port matching {query!r} did not become inactive within {timeout}s")


# Default client
gr = GretlClient()

__all__ = ["GretlClient", "PortInfo", "gr"]
