#!/usr/bin/env python3
"""Benchmark the connector's CPU and RSS during one handoff.

Usage:
    python3 scripts/bench-mcp.py ./bin/codex-opencode-executor /tmp/bench-repo

The target directory must be a clean Git repository. This performs one real
worker handoff, so it consumes a model call. Linux only (/proc sampling).
"""
import json, os, queue, subprocess, sys, threading, time

BIN = sys.argv[1]
DIR = sys.argv[2]
MODEL = os.environ.get("BENCH_MODEL", "opencode-go/deepseek-v4.1-flash")
PROMPT = os.environ.get(
    "BENCH_PROMPT",
    "Create hello.txt containing hello. Commit it with message \"add hello\". Do not modify README.md.",
)

env = os.environ.copy()
env.update({
    "OPENCODE_MODE": "local",
    "CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL": MODEL,
    "CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT": "build",
    "CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE": "yolo",
    "CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE": "worktree",
})

p = subprocess.Popen([BIN], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                     stderr=subprocess.DEVNULL, text=True, bufsize=1, env=env)
q = queue.Queue()

def pump():
    for line in p.stdout:
        q.put(line)

threading.Thread(target=pump, daemon=True).start()

def send(obj):
    p.stdin.write(json.dumps(obj) + "\n")
    p.stdin.flush()

def wait_id(want, timeout=300):
    end = time.time() + timeout
    while time.time() < end:
        try:
            line = q.get(timeout=max(0.1, end - time.time()))
        except queue.Empty:
            break
        try:
            msg = json.loads(line)
        except Exception:
            continue
        if msg.get("id") == want:
            return msg
    raise TimeoutError(want)

def read_cpu():
    with open(f"/proc/{p.pid}/stat") as f:
        fields = f.read().split()
    # utime=14, stime=15 (1-based)
    return (int(fields[13]) + int(fields[14])) / os.sysconf("SC_CLK_TCK")

def read_rss():
    try:
        with open(f"/proc/{p.pid}/status") as f:
            for line in f:
                if line.startswith("VmRSS:"):
                    return int(line.split()[1])
    except Exception:
        pass
    return 0

send({"jsonrpc":"2.0","id":1,"method":"initialize","params":{
    "protocolVersion":"2024-11-05","capabilities":{},
    "clientInfo":{"name":"bench","version":"1.0"}}})
wait_id(1)
send({"jsonrpc":"2.0","method":"notifications/initialized"})

start_cpu = read_cpu()
start = time.time()
max_rss = 0
send({"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"handoff_execute","arguments":{
    "directory": DIR,
    "prompt": PROMPT,
    "model": MODEL,
    "agent": "build",
    "permission_mode": "yolo",
    "isolation_mode": "worktree",
    "wait_seconds": 240,
    "max_final_chars": 1000,
}}})
while True:
    max_rss = max(max_rss, read_rss())
    try:
        res = wait_id(2, timeout=1)
        break
    except TimeoutError:
        continue

elapsed = time.time() - start
cpu = read_cpu() - start_cpu
out = res.get("result", res)
text = "".join(i.get("text","") for i in out.get("content",[]) if i.get("type")=="text")
try:
    payload = json.loads(text)
except Exception:
    payload = {}
print(json.dumps({
    "binary": os.path.basename(BIN),
    "status": payload.get("status"),
    "elapsed_s": round(elapsed, 2),
    "connector_cpu_s": round(cpu, 3),
    "connector_max_rss_kb": max_rss,
    "session_id": payload.get("session_id"),
}))

sid = payload.get("session_id")
if sid:
    send({"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"handoff_cleanup","arguments":{"session_id":sid,"force":True}}})
    try:
        wait_id(3, timeout=60)
    except Exception:
        pass

p.terminate()
try:
    p.wait(timeout=10)
except Exception:
    p.kill()
