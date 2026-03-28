package handlers

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/ludek/kvizovnik/internal/models"
	"github.com/ludek/kvizovnik/internal/repository"
)

type FolderHandler struct {
	folderRepo *repository.FolderRepository
	mediaRepo  *repository.MediaRepository
	uploadPath string
}

func NewFolderHandler(folderRepo *repository.FolderRepository, mediaRepo *repository.MediaRepository, uploadPath string) *FolderHandler {
	return &FolderHandler{folderRepo: folderRepo, mediaRepo: mediaRepo, uploadPath: uploadPath}
}

// ListRoots godoc
// @Summary      List root folders
// @Tags         folders
// @Produce      json
// @Success      200  {array}   models.Folder
// @Failure      500  {object}  fiber.Error
// @Router       /folders [get]
func (h *FolderHandler) ListRoots(c *fiber.Ctx) error {
	folders, err := h.folderRepo.GetRoots()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(folders)
}

// ListAll godoc
// @Summary      List all folders (flat)
// @Tags         folders
// @Produce      json
// @Success      200  {array}   models.Folder
// @Failure      500  {object}  fiber.Error
// @Router       /folders/flat [get]
func (h *FolderHandler) ListAll(c *fiber.Ctx) error {
	folders, err := h.folderRepo.GetAll()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(folders)
}

// Get godoc
// @Summary      Get a folder by ID
// @Tags         folders
// @Produce      json
// @Param        id   path      int  true  "Folder ID"
// @Success      200  {object}  models.Folder
// @Failure      400  {object}  fiber.Error
// @Failure      404  {object}  fiber.Error
// @Router       /folders/{id} [get]
func (h *FolderHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	folder, err := h.folderRepo.GetByID(uint(id))
	if err != nil {
		return fiber.ErrNotFound
	}
	return c.JSON(folder)
}

// Create godoc
// @Summary      Create a folder
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        folder  body      models.Folder  true  "Folder payload"
// @Success      201     {object}  models.Folder
// @Failure      400     {object}  fiber.Error
// @Failure      500     {object}  fiber.Error
// @Router       /folders [post]
func (h *FolderHandler) Create(c *fiber.Ctx) error {
	var folder models.Folder
	if err := c.BodyParser(&folder); err != nil {
		return fiber.ErrBadRequest
	}
	if folder.Name == "" {
		return fiber.ErrBadRequest
	}
	if err := h.folderRepo.Create(&folder); err != nil {
		return fiber.ErrInternalServerError
	}
	return c.Status(fiber.StatusCreated).JSON(folder)
}

// Delete godoc
// @Summary      Delete a folder
// @Tags         folders
// @Param        id   path      int  true  "Folder ID"
// @Success      204
// @Failure      400  {object}  fiber.Error
// @Failure      500  {object}  fiber.Error
// @Router       /folders/{id} [delete]
func (h *FolderHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	folderIDs, err := h.folderRepo.GetSubtreeFolderIDs(uint(id))
	if err != nil {
		return fiber.ErrInternalServerError
	}
	if err := h.folderRepo.Delete(uint(id)); err != nil {
		return fiber.ErrInternalServerError
	}
	for _, fid := range folderIDs {
		dir := filepath.Join(h.uploadPath, strconv.FormatUint(uint64(fid), 10))
		os.RemoveAll(dir)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ListMedia godoc
// @Summary      List media in a folder
// @Tags         folders
// @Produce      json
// @Param        id   path      int  true  "Folder ID"
// @Success      200  {array}   models.Media
// @Failure      400  {object}  fiber.Error
// @Failure      500  {object}  fiber.Error
// @Router       /folders/{id}/media [get]
func (h *FolderHandler) ListMedia(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	medias, err := h.mediaRepo.GetByFolder(uint(id))
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(medias)
}

// UploadMedia godoc
// @Summary      Upload media to a folder
// @Tags         folders
// @Accept       multipart/form-data
// @Produce      json
// @Param        id    path      int   true  "Folder ID"
// @Param        file  formData  file  true  "File to upload"
// @Success      201   {object}  models.Media
// @Failure      400   {object}  fiber.Error
// @Failure      500   {object}  fiber.Error
// @Router       /folders/{id}/media [post]
func (h *FolderHandler) UploadMedia(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}

	file, err := c.FormFile("file")
	if err != nil {
		return fiber.ErrBadRequest
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	var mediaType string
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		mediaType = "image"
	case ".mp3", ".wav", ".ogg", ".flac":
		mediaType = "sound"
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "unsupported file type; allowed: jpg, png, gif, webp, mp3, wav, ogg, flac"})
	}

	dir := filepath.Join(h.uploadPath, strconv.FormatUint(id, 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fiber.ErrInternalServerError
	}

	filename := filepath.Base(file.Filename)
	destPath := filepath.Join(dir, filename)
	if err := c.SaveFile(file, destPath); err != nil {
		return fiber.ErrInternalServerError
	}

	urlPath := "/api/content/" + strconv.FormatUint(id, 10) + "/" + filename

	media := &models.Media{
		FolderID: uint(id),
		Name:     strings.TrimSuffix(filename, ext),
		Type:     mediaType,
		Path:     urlPath,
	}
	if err := h.mediaRepo.Create(media); err != nil {
		return fiber.ErrInternalServerError
	}
	return c.Status(fiber.StatusCreated).JSON(media)
}

// DeleteMedia godoc
// @Summary      Delete a media item
// @Tags         folders
// @Param        id       path  int  true  "Folder ID"
// @Param        mediaId  path  int  true  "Media ID"
// @Success      204
// @Failure      400  {object}  fiber.Error
// @Failure      500  {object}  fiber.Error
// @Router       /folders/{id}/media/{mediaId} [delete]
func (h *FolderHandler) DeleteMedia(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("mediaId"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	media, err := h.mediaRepo.GetByID(uint(id))
	if err != nil {
		return fiber.ErrNotFound
	}
	if err := h.mediaRepo.Delete(uint(id)); err != nil {
		return fiber.ErrInternalServerError
	}
	filePath := filepath.Join(h.uploadPath, strconv.FormatUint(uint64(media.FolderID), 10), filepath.Base(media.Path))
	os.Remove(filePath)
	return c.SendStatus(fiber.StatusNoContent)
}
