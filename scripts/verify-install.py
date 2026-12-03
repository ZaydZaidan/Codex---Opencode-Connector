#!/usr/bin/env python3
"""Verify a Codex × OpenCode Connector installation over MCP/STDIO.

Usage:
    python3 scripts/verify-install.py [path/to/codex-opencode-executor]
    BINARY=/path/to/binary python3 scripts/verify-install.py

Environment:
    VERIFY_MODEL   optional worker model (provider/model)
    VERIFY_TIMEOUT seconds to wait for the health call (default 120)

Exit codes:
    0  initialization, tools/list, and handoff_health succeeded
    1  any check failed
    2  bad usage / binary not found
"""
from __future__ import annotations

import json
import os
import queue
import subprocess
import sys
import threading
import time


def main() -> int:
    binary = (
        sys.argv[1]
        if len(sys.argv) > 1
        else os.environ.get("BINARY", "./bin/codex-opencode-executor")
    )
    binary = os.path.abspath(binary)
    if not os.path.isfile(binary) or not os.access(binary, os.X_OK):
        print(f"error: not an executable: {binary}", file=sys.stderr)
        return 2

    timeout = float(os.environ.get("VERIFY_TIMEOUT", "120"))
    env = os.environ.copy()
    env.setdefault("OPENCODE_MODE", "local")
    env.setdefault("CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE", "inherit")
    env.setdefault("CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE", "auto")
    model = os.environ.get("VERIFY_MODEL")
    if model:
        env["CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL"] = model

    proc = subprocess.Popen(
        [binary],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        bufsize=1,
        env=env,
    )
    messages: queue.Queue[tuple[str, str]] = queue.Queue()

    def pump(stream, kind):
        for line in stream:
            messages.put((kind, line))

    threading.Thread(target=pump, args=(proc.stdout, "out"), daemon=True).start()
    threading.Thread(target=pump, args=(proc.stderr, "err"), daemon=True).start()

    def send(obj):
        assert proc.stdin is not None
        proc.stdin.write(json.dumps(obj) + "\n")
        proc.stdin.flush()

    def wait_for(request_id, limit):
        deadline = time.time() + limit
        while time.time() < deadline:
            try:
                kind, line = messages.get(timeout=max(0.1, deadline - time.time()))
            except queue.Empty:
                break
            if kind == "err":
                continue
            try:
                payload = json.loads(line)
            except json.JSONDecodeError:
                continue
            if payload.get("id") == request_id:
                return payload
        raise TimeoutError(f"timed out waiting for request {request_id}")

    try:
        send(
            {
                "jsonrpc": "2.0",
                "id": 1,
                "method": "initialize",
                "params": {
                    "protocolVersion": "2024-11-05",
                    "capabilities": {},
                    "clientInfo": {"name": "verify-install", "version": "1.0"},
                },
            }
        )
        init = wait_for(1, 30)
        server = init.get("result", {}).get("serverInfo", {})
        print(f"initialize: ok ({server.get('name', 'unknown')} {server.get('version', '')})".strip())

        send({"jsonrpc": "2.0", "method": "notifications/initialized"})
        send({"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}})
        tools = wait_for(2, 30).get("result", {}).get("tools", [])
        names = sorted(t["name"] for t in tools)
        print(f"tools: {len(names)}")
        print("  " + ", ".join(names))

        send(
            {
                "jsonrpc": "2.0",
                "id": 3,
                "method": "tools/call",
                "params": {"name": "handoff_health", "arguments": {}},
            }
        )
        health = wait_for(3, timeout)
        result = health.get("result", health)
        structured = result.get("structuredContent")
        if structured is None:
            text = "".join(
                item.get("text", "")
                for item in result.get("content", [])
                if item.get("type") == "text"
            )
            try:
                structured = json.loads(text)
            except json.JSONDecodeError:
                structured = {"raw": text}

        ok = bool(structured.get("ok"))
        print(f"handoff_health: {'ok' if ok else 'FAILED'}")
        if not ok:
            print(json.dumps(structured, indent=2), file=sys.stderr)
            return 1
        print(f"  base_url: {structured.get('base_url', '')}")
        return 0
    except Exception as exc:  # noqa: BLE001 - CLI diagnostic boundary
        print(f"error: {exc}", file=sys.stderr)
        return 1
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            proc.kill()


if __name__ == "__main__":
    raise SystemExit(main())
