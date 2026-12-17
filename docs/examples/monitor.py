"""Publish a five-step job or track a growing download file in ScriptBoard."""

import argparse
import json
import os
import tempfile
import time
import uuid
from datetime import datetime, timezone
from pathlib import Path


def publish(path, **state):
    state["updatedAt"] = datetime.now(timezone.utc).isoformat()
    with tempfile.NamedTemporaryFile("w", encoding="utf-8", dir=path.parent, delete=False) as output:
        temporary = Path(output.name)
        json.dump(state, output, ensure_ascii=False, allow_nan=False)
    try:
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)
    print(state["status"], state["progress"], flush=True)


def download(path, source, total, interval):
    previous, start = source.stat().st_size, time.monotonic()
    while True:
        size, now = source.stat().st_size, time.monotonic()
        speed = max(0, size - previous) / max(0.01, now - start)
        publish(path, type="download", title=source.name, status="completed" if size >= total else "running",
                progress={"value": min(size, total), "max": total},
                metrics=[{"label": "Speed", "value": f"{speed / 1048576:.2f} MiB/s"},
                         {"label": "Size", "value": f"{size:,} / {total:,} B"}])
        if size >= total:
            return
        previous, start = size, now
        time.sleep(interval)


def job(path, interval, timeout):
    request = uuid.uuid4().hex
    threads = 2
    logs = []
    for completed in range(6):
        state = dict(type="task", title="Python · Build", status="completed" if completed == 5 else "running",
                     progress={"value": completed, "max": 5}, logs=logs,
                     message=f"{completed}/5 · {threads} workers")
        if completed == 2:
            publish(path, **{**state, "status": "waiting", "requestId": request,
                    "actions": [{"id": "continue", "label": "Continue"}],
                    "params": [{"key": "threads", "label": "Workers", "value": threads, "min": 1, "max": 8}]})
            deadline = time.monotonic() + timeout
            last = ""
            while time.monotonic() < deadline:
                try:
                    reply = json.loads(path.with_name("reply.json").read_text(encoding="utf-8"))
                except (FileNotFoundError, json.JSONDecodeError):
                    reply = {}
                if reply.get("requestId") == request and reply.get("revision") != last:
                    last = reply.get("revision")
                    value = reply.get("params", {}).get("threads", threads)
                    if type(value) is int and 1 <= value <= 8:
                        threads = value
                        if reply.get("action") == "continue":
                            break
                    publish(path, **{**state, "status": "waiting", "requestId": request,
                            "message": f"{threads} workers · press Continue",
                            "actions": [{"id": "continue", "label": "Continue"}],
                            "params": [{"key": "threads", "label": "Workers", "value": threads, "min": 1, "max": 8}]})
                time.sleep(0.2)
            else:
                publish(path, **{**state, "status": "failed", "message": "Review timed out"})
                raise TimeoutError("Review timed out")
            state["message"] = f"Confirmed · {threads} workers"
        publish(path, **state)
        if completed < 5:
            time.sleep(interval)
            logs.append(f"Step {completed + 1} completed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("state", type=Path, help="state.json path copied from Devices")
    parser.add_argument("--file", type=Path, help="growing file to measure instead of running the demo job")
    parser.add_argument("--total", type=int, help="expected file size in bytes")
    parser.add_argument("--interval", type=float, default=3)
    parser.add_argument("--timeout", type=float, default=600)
    args = parser.parse_args()
    if args.state.name != "state.json" or not args.state.parent.is_dir() or args.interval < 0.1:
        parser.error("Use a share's state.json path and an interval of at least 0.1 seconds")
    if args.file:
        if not args.total or args.total <= 0 or args.file.resolve() == args.state.resolve():
            parser.error("Specify a separate file and a positive --total")
        download(args.state, args.file, args.total, args.interval)
    else:
        job(args.state, args.interval, args.timeout)
