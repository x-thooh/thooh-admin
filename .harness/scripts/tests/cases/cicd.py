"""ci：不依赖本机的执行点。

夹具是一棵只有 `.github/workflows/` 的假仓库。四条断言各一个违规样本：
没有工作流 / 有工作流但不跑门禁 / 跑门禁但标了 continue-on-error / 工作流没入库。
正对照两条：跑 `make check`（应 0 条）、跑超集 `make check-all`（也应 0 条）——
只造反例判不出这条断言是不是永远在报。
`CICD004` 要 git：夹具里现建一个临时仓库并 `git add`，不入库的那份故意不 add。
"""


from scopes import cicd as sc_cicd
from support import codes_of, ctx_for, git, new_root

NAME = "cicd"

WF = ".github/workflows/verify.yml"

OK = """
jobs:
  verify:
    steps:
      - run: make check
"""


def codes_for(files, init_git=False, add=()):
    root = new_root(files)
    if init_git:
        git(root, "init", "-q")
        for rel in add:
            git(root, "add", "--", rel)
    out = []
    sc_cicd.run(ctx_for(root), out)
    return codes_of(out)


def cases():
    return [
        ("CICD001", "没有任何工作流：远端没有执行点",
         "CICD001" in codes_for({"README.md": "空空如也\n"})),
        ("CICD002", "有工作流但跑的是别的目标（make test）",
         "CICD002" in codes_for({WF: "jobs:\n  v:\n    steps:\n      - run: make test\n"})),
        ("CICD003", "跑门禁但标了 continue-on-error: true——红不了的门禁",
         "CICD003" in codes_for({WF: "jobs:\n  v:\n    steps:\n      - run: make check\n"
                                   "        continue-on-error: true\n"})),
        ("CICD004", "工作流在磁盘上但没入库：远端永远不会跑它",
         "CICD004" in codes_for({WF: OK}, init_git=True)),
        ("CICD00n", "正对照：工作流跑 make check 且已入库",
         bool(codes_for({WF: OK}, init_git=True, add=[WF]))),
        ("CICD00m", "正对照：工作流跑超集 make check-all 且已入库",
         bool(codes_for({WF: """
jobs:
  v:
    steps:
      - run: make check-all
"""}, init_git=True, add=[WF]))),
    ]
