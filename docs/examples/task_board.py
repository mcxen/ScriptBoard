"""Run a five-step report with a ScriptBoard review after step two."""

import argparse
import json
import os
from pathlib import Path
import sys
import tempfile
import time
import uuid


def default_path():
    root = os.environ.get("SCRIPTBOARD_DATA")
    if not root:
        if sys.platform == "darwin":
            config = Path.home() / "Library" / "Application Support"
        elif sys.platform == "win32":
            config = Path(os.environ["APPDATA"])
        else:
            config = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config")
        root = config / "ScriptBoard"
    return Path(root) / "bars" / "task-board" / "task.json"


def publish(path, state):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(
        mode="w", encoding="utf-8", dir=path.parent, delete=False
    ) as output:
        temp = Path(output.name)
        json.dump(state, output, ensure_ascii=False, allow_nan=False)
    try:
        os.replace(temp, path)
    finally:
        temp.unlink(missing_ok=True)
    print(json.dumps(state, ensure_ascii=False), flush=True)


def wait_for_reply(path, run_id, request_id, timeout):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        try:
            reply = json.loads(path.read_text(encoding="utf-8"))
        except (FileNotFoundError, json.JSONDecodeError):
            reply = {}
        if reply.get("runId") == run_id and reply.get("requestId") == request_id:
            params = reply["params"]
            limit = params["limit"]
            if type(limit) is not int or not 1 <= limit <= 5:
                raise ValueError("limit 必须是 1 至 5 的整数")
            if type(params["descending"]) is not bool:
                raise ValueError("descending 必须是布尔值")
            return params
        time.sleep(0.2)
    raise TimeoutError("等待确认超时")


def run(path, seconds, timeout):
    if path.exists():
        current = json.loads(path.read_text(encoding="utf-8"))
        if current.get("status") in {"running", "waiting"}:
            raise SystemExit(f"已有任务在运行或等待确认，请先检查 {path}")
    steps = ["读取样本", "去除重复值", "按确认的参数排序", "选取结果", "生成报告"]
    run_id = uuid.uuid4().hex
    state = dict(runId=run_id, title="样本分析", steps=steps, completed=0, total=len(steps))
    try:
        for index, name in enumerate(steps):
            if index == 2:
                request_id = uuid.uuid4().hex
                publish(path, dict(state, status="waiting", requestId=request_id,
                                   message="确认结果数量（1 至 5）及排序方式。",
                                   paramLabels={"limit": "结果数量", "descending": "从大到小排序"},
                                   params={"limit": 3, "descending": True}))
                params = wait_for_reply(path.with_name("reply.json"), run_id, request_id, timeout)
            publish(path, dict(state, status="running", message=name,
                               stepStartedAt=time.time_ns() // 1_000_000,
                               stepDurationMs=int(seconds * 1000)))
            time.sleep(seconds)
            if index == 0:
                samples = [8, 3, 3, 17, 2, 5]
            elif index == 1:
                samples = list(set(samples))
            elif index == 2:
                samples.sort(reverse=params["descending"])
            elif index == 3:
                samples = samples[:params["limit"]]
            else:
                state["data"] = {"result": samples, "params": params}
            state["completed"] += 1
        publish(path, dict(state, status="completed", message="结果为 " + str(samples)))
    except KeyboardInterrupt:
        publish(path, dict(state, status="cancelled", message="已停止"))
        raise
    except Exception as error:
        publish(path, dict(state, status="failed", message=str(error)))
        raise


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--task-file", type=Path, default=default_path())
    parser.add_argument("--seconds", type=float, default=2, help="模拟每一步的执行时间")
    parser.add_argument("--timeout", type=float, default=600, help="确认超时秒数")
    args = parser.parse_args()
    if args.task_file.name != "task.json" or args.seconds < 0 or args.timeout <= 0:
        parser.error("请指定 task.json 文件、非负执行时间和正数超时时间")
    run(args.task_file, args.seconds, args.timeout)
