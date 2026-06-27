package controller

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"

	socksconsole "github.com/mhsanaei/3x-ui/v3/service/socks_console"
	"github.com/mhsanaei/3x-ui/v3/web/middleware"
	"github.com/mhsanaei/3x-ui/v3/web/session"

	"github.com/gin-gonic/gin"
)

//go:embed socks_console.html
var socksConsoleFS embed.FS

// SocksConsoleController provides the enterprise SOCKS5 visual dashboard.
type SocksConsoleController struct {
	BaseController
}

func NewSocksConsoleController(g *gin.RouterGroup) *SocksConsoleController {
	a := &SocksConsoleController{}
	a.initRouter(g)
	return a
}

func (a *SocksConsoleController) initRouter(g *gin.RouterGroup) {
	g = g.Group("/panel/socks")
	g.Use(a.checkLogin)

	g.GET("", a.page)
	g.GET("/", a.page)
	g.GET("/api/snapshot", a.snapshot)
	g.GET("/api/check", a.checkAll)
	g.GET("/api/export-xray", a.exportXray)

	g.POST("/api/node", middleware.CSRFMiddleware(), a.upsertNode)
	g.POST("/api/node/remove", middleware.CSRFMiddleware(), a.removeNode)
	g.POST("/api/mapping", middleware.CSRFMiddleware(), a.setMapping)
	g.POST("/api/mapping/remove", middleware.CSRFMiddleware(), a.removeMapping)
}

func (a *SocksConsoleController) page(c *gin.Context) {
	tpl, err := socksConsoleFS.ReadFile("socks_console.html")
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	nonce := template.HTMLEscapeString(c.GetString("csp_nonce"))
	basePath := template.HTMLEscapeString(c.GetString("base_path"))
	csrf, _ := session.EnsureCSRFToken(c)
	csrf = template.HTMLEscapeString(csrf)
	c.Header("Cache-Control", "no-store")
	baseJSON, _ := json.Marshal(basePath)
	csrfJSON, _ := json.Marshal(csrf)
	body := string(tpl)
	body = strings.ReplaceAll(body, "{{BASE_PATH}}", basePath)
	body = strings.ReplaceAll(body, "{{NONCE}}", nonce)
	body = strings.ReplaceAll(body, "{{BASE_JSON}}", string(baseJSON))
	body = strings.ReplaceAll(body, "{{CSRF_JSON}}", string(csrfJSON))
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(body))
}

func (a *SocksConsoleController) snapshot(c *gin.Context) {
	jsonObj(c, socksconsole.SnapshotState(), nil)
}

func (a *SocksConsoleController) checkAll(c *gin.Context) {
	jsonObj(c, socksconsole.CheckAll(), nil)
}

func (a *SocksConsoleController) exportXray(c *gin.Context) {
	jsonObj(c, socksconsole.ExportXraySnippet(), nil)
}

func (a *SocksConsoleController) upsertNode(c *gin.Context) {
	var form socksconsole.Node
	if err := c.ShouldBindJSON(&form); err != nil {
		jsonMsg(c, "invalid node payload", err)
		return
	}
	node, err := socksconsole.UpsertNode(form)
	jsonObj(c, node, err)
}

func (a *SocksConsoleController) removeNode(c *gin.Context) {
	var form struct {
		Tag string `json:"tag"`
	}
	if err := c.ShouldBindJSON(&form); err != nil {
		jsonMsg(c, "invalid remove payload", err)
		return
	}
	err := socksconsole.RemoveNode(form.Tag)
	jsonObj(c, socksconsole.SnapshotState(), err)
}

func (a *SocksConsoleController) setMapping(c *gin.Context) {
	var form socksconsole.Mapping
	if err := c.ShouldBindJSON(&form); err != nil {
		jsonMsg(c, "invalid mapping payload", err)
		return
	}
	mapping, err := socksconsole.SetMapping(form)
	jsonObj(c, mapping, err)
}

func (a *SocksConsoleController) removeMapping(c *gin.Context) {
	var form struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&form); err != nil {
		jsonMsg(c, "invalid remove payload", err)
		return
	}
	err := socksconsole.RemoveMapping(form.Email)
	jsonObj(c, socksconsole.SnapshotState(), err)
}
