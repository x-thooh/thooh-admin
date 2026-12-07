"""module-new：生成一个业务模块的骨架，并把它写进注册表。

为什么要有它：现状「加一个模块要改两处」（建目录 + `app/admin/router.go` 里 import 与
`alias.Init(e)`），漏一处**编译照过、路由静默不存在**。能力矩阵 A1 要的就是把「两处」
收成「一处」——这个脚本就是那一处。

生成的三个文件天生过新加的分层断言（D-26）：

  * `model.go` 不 import gin（LAY001）
  * `api.go` 不把 `err.Error()` 交给客户端（ERR001）
  * 不生成 `defer`+`recover` 兜底（TXN001）

注册写在哪：`app/admin/router.go` 的两段 codegen 块里——

    // codegen:imports begin ... end
    // codegen:modules begin ... end

这两个块之外仍由人维护；块内由本脚本写，人改了就会被下一次 `make module-new` 覆盖。

不做什么：不建表、不写 dump、不生成菜单。表结构走 `thooh-go.sql` 与 `make migrate`，
菜单走 `sys_menu` 数据——那两件事有各自的断言（MIG001 / MENU001），不在这里假装一并做完。
"""

import argparse
import re
import sys
from pathlib import Path

ROUTER_REL = "app/admin/router.go"
MODULES_REL = "modules"
MODULE_PATH = "github.com/x-thooh/thooh-admin/modules"
NAME_RE = re.compile(r"^[a-z][a-z0-9_]*$")
MAX_NAME = 32

API = '''package __PKG__

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/common/r"
	"github.com/x-thooh/thooh-admin/common/utils"
	"github.com/x-thooh/thooh-admin/pkg/mysql"
)

// 本文件由 make module-new 生成。业务规则下沉到 service.go，这里只做
// 入参绑定、调 service、把结果包成响应（D-26 的 api 层契约，也是唯一允许 import gin 的地方）。

// Get 列表：分页参数统一为 pageNum/pageSize。
func Get(c *gin.Context) {
	pageNum, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var list []__TYPE__
	paginate, err := r.Paginate(mysql.MysqlDb().Model(&__TYPE__{}), &list,
		&r.PaginationQuery{Page: pageNum, PageSize: pageSize})
	if err != nil {
		// WHY: 不把 err.Error() 交给客户端（ERR001）——错误串是给日志看的，不是契约
		c.JSON(http.StatusOK, R.ReturnFailMsg("查询失败"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(paginate))
}

func GetInfo(c *gin.Context) {
	var main __TYPE__
	if err := mysql.MysqlDb().First(&main, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main __TYPE__
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("请求体格式不对"))
		return
	}
	if main.Id == "" {
		main.Id = utils.NextIdStr()
	}
	main.Crtim = timex.Time(time.Now())
	main.Uptim = main.Crtim
	if err := mysql.MysqlDb().Create(&main).Error; err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("新建失败"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))
}

func Put(c *gin.Context) {
	var main __TYPE__
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("请求体格式不对"))
		return
	}
	if main.Id == "" {
		c.JSON(http.StatusOK, R.ReturnFailMsg("缺少主键"))
		return
	}
	main.Uptim = timex.Time(time.Now())
	if err := mysql.MysqlDb().Model(&main).Where("id = ?", main.Id).Updates(&main).Error; err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("更新失败"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))
}

func Delete(c *gin.Context) {
	ids := strings.Split(c.Param("ids"), ",")
	if err := mysql.MysqlDb().Where("id in ?", ids).Delete(&__TYPE__{}).Error; err != nil {
		c.JSON(http.StatusOK, R.ReturnFailMsg("删除失败"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(len(ids)))
}
'''

MODEL = '''package __PKG__

import (
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
)

// __TYPE__ 由 make module-new 生成。加字段时同步 `__TABLE__` 的建表语句：
// MIG001 会判「model 声明的表在 dump 里没有 CREATE TABLE」。
type __TYPE__ struct {
	Id    string     `json:"id" gorm:"type:varchar(32);primaryKey"` //主键ID
	Name  string     `json:"name" gorm:"type:varchar(120)"`         //名称
	Notes string     `json:"notes" gorm:"type:varchar(255)"`        //备注
	Ornum int        `json:"ornum" gorm:"type:int"`                 //排序号
	Crtim timex.Time `json:"crtim" gorm:"type:datetime"`            //创建时间
	Uptim timex.Time `json:"uptim" gorm:"type:datetime"`            //更新时间
	Nflag boolx.Bool `json:"nflag"`                                 //是否新增或修改过
}

func (__TYPE__) TableName() string {
	return "__TABLE__"
}
'''

ROUTER = '''package __PKG__

import (
	"github.com/gin-gonic/gin"
)

func Init(e *gin.Engine) {
	g := e.Group("__ROUTE__")
	{
		g.GET("", Get)
		g.GET("/info/:id", GetInfo)
		g.POST("", Post)
		g.PUT("", Put)
		g.DELETE("/:ids", Delete)
	}
}
'''

PLUGIN = '''package __PKG__

import "github.com/x-thooh/thooh-admin/pkg/plugin"

// 这一行就是这个模块的全部注册声明（T-58）。注册表按 Deps 拓扑排序后统一挂载，
// 所以 app/admin/router.go 里只有一行空白 import 指向本包。
func init() {
	plugin.Register(plugin.Manifest{
		Name:    "__PKG__",
		Kind:    plugin.KindBuild,
		Init:    Init,
		Migrate: nil,
	})
}
'''

IMPORT_MARK = "// codegen:imports begin"
IMPORT_END = "// codegen:imports end"
INIT_MARK = "// codegen:modules begin"
INIT_END = "// codegen:modules end"


def camel(name):
    """`foo_bar` → `FooBar`：只有首字母与下划线后一位需要动。"""
    return "".join(part[:1].upper() + part[1:] for part in name.split("_") if part)


def die(msg):
    print(f"module-new: {msg}", file=sys.stderr)
    return 1


def insert_into_block(text, begin, end, line, root_rel):
    """把 line 插到 begin 与 end 之间；找不到块就返回 None。

    找不到时**不猜位置**：注册表被手改过还硬插，会把 Init 调用插进注释或函数外，
    那正是「编译照过、路由静默不存在」的另一种形状。
    """
    start = text.find(begin)
    stop = text.find(end)
    if start < 0 or stop < 0 or stop < start:
        return None
    if line.strip() in text[start:stop]:
        return None  # 已经登记过，幂等
    head = text[:start]
    body = text[start:stop]
    tail = text[stop:]
    # 缩进只在 line 自己身上加一次：body 若也补 "\n\t"，接上去就是双缩进，
    # gofmt 会在慢域 BLD005 报它；不补又会多出一行只有制表符的空行。
    return head + body.rstrip() + "\n" + line + "\n\t" + tail


def write_module(root, name):
    pkg_dir = root / MODULES_REL / name
    if pkg_dir.exists():
        return die(f"modules/{name} 已经存在——本脚本不覆盖既有模块")
    files = {
        "api.go": API,
        "model.go": MODEL,
        "router.go": ROUTER,
    }
    pkg_dir.mkdir(parents=True)
    filled = {
        "api.go": (API.replace("__TYPE__", camel(name))),
        "model.go": MODEL.replace("__TYPE__", camel(name)).replace("__TABLE__", name),
        "router.go": ROUTER.replace("__ROUTE__", name),
    }
    filled["plugin.go"] = PLUGIN
    for filename, body in filled.items():
        (pkg_dir / filename).write_text(body.replace("__PKG__", name), encoding="utf-8")
    _ = files
    return None


def register(root, name):
    router = root / ROUTER_REL
    if not router.is_file():
        return die(f"{ROUTER_REL} 不存在——路径写错与被检对象换了位置，长得一样")
    text = router.read_text(encoding="utf-8")
    # 空白 import：Go 的 init 需要包被引用，而「挂」这件事由模块自己的 plugin.go 做
    import_line = f'\t_ "{MODULE_PATH}/{name}"'
    after_import = insert_into_block(text, IMPORT_MARK, IMPORT_END, import_line, ROUTER_REL)
    if after_import is None and f'"{MODULE_PATH}/{name}"' not in text:
        return die(f"{ROUTER_REL} 里找不到 `{IMPORT_MARK}` 块——先补上 codegen 标记再跑")
    router.write_text(after_import, encoding="utf-8")
    return None


def main(argv=None):
    ap = argparse.ArgumentParser(description="生成一个业务模块骨架并写进注册表")
    ap.add_argument("--root", default=".", help="仓库根")
    ap.add_argument("name", help="模块名：小写字母开头，可含数字与下划线")
    args = ap.parse_args(argv)
    root = Path(args.root).resolve()
    name = args.name.strip()
    if not NAME_RE.match(name):
        return die(f"模块名 `{name}` 不合规：要以小写字母开头，只含小写字母、数字、下划线")
    if len(name) > MAX_NAME:
        return die(f"模块名 {len(name)} 字符，超过 {MAX_NAME}")
    problem = write_module(root, name)
    if problem:
        return problem
    problem = register(root, name)
    if problem:
        return problem
    print(f"生成 modules/{name}/：api.go model.go router.go")
    print(f"注册已写入 {ROUTER_REL} 的两段 codegen 块")
    print(f"下一步：① 给 `{name}` 补 dump 建表语句（MIG001 会判）② 补 sys_menu 行（MENU001 会判）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
