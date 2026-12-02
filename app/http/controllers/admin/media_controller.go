package admin

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/http/middleware"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/query"
)

var allowedExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".svg": true, ".pdf": true, ".txt": true, ".csv": true, ".zip": true,
}

type MediaController struct{}

func NewMediaController() *MediaController {
	return &MediaController{}
}

// Index renders the Media Library page with search and pagination.
func (c *MediaController) Index(ctx contractshttp.Context) contractshttp.Response {
	search := strings.TrimSpace(ctx.Request().Query("search"))
	pageRes, err := query.Paginate(
		database.DB().Preload("User"),
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 18),
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{"id": "id", "size": "size"},
			DefaultSort:  "id desc",
			SearchCols:   []string{"original_name", "mime_type"},
		},
		resources.NewMediaResource,
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "加载媒体库失败")
	}

	return inertia.Render(ctx, "Media/Index", map[string]any{
		"media":   pageRes,
		"filters": map[string]any{"search": search},
	})
}

// Upload handles authenticated file uploads into ./storage/uploads/YYYYMM/, persists Media record, and returns JSON metadata.
func (c *MediaController) Upload(ctx contractshttp.Context) contractshttp.Response {
	maxMB := facades.Config().GetInt("filesystems.upload_max_size_mb", 10)
	if maxMB <= 0 {
		maxMB = 10
	}
	maxBytes := int64(maxMB) * 1024 * 1024

	req := ctx.Request().Origin()
	if err := req.ParseMultipartForm(maxBytes); err != nil {
		return ctx.Response().Json(stdhttp.StatusBadRequest, map[string]any{"message": "无法解析上传文件"})
	}

	file, header, err := req.FormFile("file")
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusBadRequest, map[string]any{"message": "请选择要上传的文件"})
	}
	defer func() { _ = file.Close() }()

	if header.Size > maxBytes {
		return ctx.Response().Json(stdhttp.StatusRequestEntityTooLarge, map[string]any{
			"message": fmt.Sprintf("文件大小不能超过 %dMB", maxMB),
		})
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExtensions[ext] {
		return ctx.Response().Json(stdhttp.StatusUnprocessableEntity, map[string]any{
			"message": "不支持的文件类型：" + ext,
		})
	}

	ym := time.Now().Format("200601")
	dir := filepath.Join("storage", "uploads", ym)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"message": "创建上传目录失败"})
	}

	randBytes := make([]byte, 12)
	_, _ = rand.Read(randBytes)
	storedName := hex.EncodeToString(randBytes) + ext
	fullPath := filepath.Join(dir, storedName)

	dst, err := os.Create(fullPath)
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"message": "保存文件失败"})
	}
	defer func() { _ = dst.Close() }()

	written, err := io.Copy(dst, file)
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"message": "写入文件失败"})
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	var userID uint
	if u := middleware.CurrentUser(ctx); u != nil {
		userID = u.ID
	}

	publicURL := "/uploads/" + ym + "/" + storedName
	record := models.Media{
		UserID:       userID,
		Disk:         "local",
		Path:         fullPath,
		URL:          publicURL,
		OriginalName: header.Filename,
		MimeType:     mimeType,
		Size:         written,
	}
	if db := database.DB(); db != nil {
		_ = db.Create(&record).Error
	}

	return ctx.Response().Json(stdhttp.StatusOK, resources.NewMediaResource(record))
}

// Destroy deletes a media record and removes the local file if present.
func (c *MediaController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()

	var item models.Media
	if err := db.First(&item, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/media", "error", i18n.TCtx(ctx, "media.not_found"))
	}

	if item.Disk == "local" && strings.HasPrefix(filepath.Clean(item.Path), filepath.Join("storage", "uploads")) {
		_ = os.Remove(item.Path)
	}
	if err := db.Delete(&item).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/media", "error", i18n.TCtx(ctx, "media.not_found"))
	}

	return inertia.RedirectWithFlash(ctx, "/admin/media", "success", i18n.TCtx(ctx, "media.deleted"))
}
