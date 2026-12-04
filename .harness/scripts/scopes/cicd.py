"""cicd: 不依赖本机的执行点——远端跑的是不是本地那条门禁。

  CICD001  `.github/workflows/` 下没有任何工作流：钩子能被 `--no-verify` 绕过，没有远端
         执行点就等于「规则只在装了钩子的那台机器上成立」
  CICD002  工作流里没有一步跑 `make check`（或它的超集 `make check-all`）：远端跑的若不是
         本地那条命令，两边迟早各绿各的
  CICD003  跑门禁的那一步带 `continue-on-error: true` 或 `if: false`：形式上的执行点，
         红不了的门禁比没有更坏——它给绿灯
  CICD004  工作流文件没被 git 跟踪（多半是 `.gitignore` 的 `.*` 把它吃了）：本域按磁盘判，
         而远端只认入库的字节——本地 0 ERROR、远端从没跑过，两边都觉得自己是对的

为什么单独一个域而不是塞进 hooks：`hooks` 判的是**本地落笔**（core.hooksPath 指对了没），
本域判的是**远端落地**（绕不过的那一道在哪）。两者失败态不同：钩子没装只影响这台机器，
远端缺席影响所有人。硬规则 14（入口那张表）也不该把两件事写成一条。

判不了的地方写清楚：「这个工作流在 GitHub 上真的会跑」判不了——本域只读磁盘。远端是否
启用 Actions、仓库是否有额度、branch protection 是否真把它设成必需，都是仓库外的事实。
"""

import re
import subprocess
from pathlib import Path

import gitenv

from .common import add, rel_to

NAME = "cicd"
PLAN = "至少一个不依赖本机的执行点：工作流真实存在、跑的是本地同一条 make 门禁、且没被形式化地跳过"
REFLECT = ("CICD001", "CICD002", "CICD003", "CICD004")

WORKFLOW_DIR = ".github/workflows"
GATE_CMD = re.compile(r"make\s+(check-all|check)\b")
SKIP_MARKERS = ("continue-on-error: true", "continue-on-error:true", "if: false", "if: ${{ false }}")


def workflow_files(root):
    d = Path(root) / WORKFLOW_DIR
    if not d.is_dir():
        return []
    return sorted(p for p in d.iterdir() if p.suffix in (".yml", ".yaml"))


def tracked(root, rel):
    """True/False = 这个路径入库了没；None = 这里没有 git，判不了。"""
    probe = subprocess.run(["git", "-C", str(root), "rev-parse", "--git-dir"],
                           check=False, capture_output=True, text=True, env=gitenv.clean())
    if probe.returncode != 0:
        return None
    ls = subprocess.run(["git", "-C", str(root), "ls-files", "--error-unmatch", "--", rel],
                        check=False, capture_output=True, text=True, env=gitenv.clean())
    return ls.returncode == 0


def gate_lines(text):
    """返回 (行号, 内容) 列表：真正跑 make check 的那几行。"""
    return [(i, line) for i, line in enumerate(text.splitlines(), 1) if GATE_CMD.search(line)]


def run(ctx, findings):
    root = Path(ctx["root"])
    files = workflow_files(root)
    if not files:
        add(findings, "ERROR", NAME, WORKFLOW_DIR, 1, "CICD001",
            "没有工作流：pre-commit 能被 `git commit --no-verify` 绕过，"
            "没有不依赖本机的执行点，规则就只在装了钩子的那台机器上成立")
        return
    hits = 0
    for path in files:
        rel = rel_to(root, path)
        try:
            text = path.read_text(encoding="utf-8")
        except OSError as exc:
            add(findings, "ERROR", NAME, rel, 1, "CICD001", f"读不了：{exc}")
            continue
        state = tracked(root, rel)
        if state is False:
            add(findings, "ERROR", NAME, rel, 1, "CICD004",
                "工作流文件没被 git 跟踪：远端只跑入库的字节，本地按磁盘判会一路绿——"
                "先看 `.gitignore` 是不是把 `.github` 吃掉了（`.*` 会）")
        elif state is None:
            ctx.setdefault("not_applicable", []).append(
                f"{NAME}:{rel} 是否入库判不了——这里没有 git 可问")
        lines = gate_lines(text)
        if not lines:
            continue
        hits += len(lines)
        if any(marker in text for marker in SKIP_MARKERS):
            add(findings, "ERROR", NAME, rel, lines[0][0], "CICD003",
                "跑门禁的工作流里出现 `continue-on-error: true` 或 `if: false`："
                "红不了的执行点给的是绿灯，比没有更坏")
    if not hits:
        add(findings, "ERROR", NAME, WORKFLOW_DIR, 1, "CICD002",
            "工作流跑了，但没有一步是 `make check`（或 `make check-all`）："
            "远端与本地不是同一条门禁，两边各绿各的只是时间问题")

    # 判不了的两件事写进 not_applicable，不当作通过
    ctx.setdefault("not_applicable", []).append(
        f"{NAME}:远端是否真的启用 Actions、是否设成合并必需（branch protection）——磁盘上看不出来")
