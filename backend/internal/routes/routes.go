package routes

import (
	"github.com/gofiber/fiber/v2"
	fiberswagger "github.com/gofiber/swagger"
	"github.com/ludek/kvizovnik/internal/handlers"
	_ "github.com/ludek/kvizovnik/docs"
)

func Register(app *fiber.App, quizH *handlers.QuizHandler, folderH *handlers.FolderHandler, uploadPath string) {
	app.Get("/api/docs/*", fiberswagger.HandlerDefault)

	// Serve uploaded media files
	app.Static("/api/content", uploadPath)

	api := app.Group("/api")

	// Folders & media
	folders := api.Group("/folders")
	folders.Get("/", folderH.ListRoots)
	folders.Get("/flat", folderH.ListAll)
	folders.Post("/", folderH.Create)
	folders.Get("/:id", folderH.Get)
	folders.Delete("/:id", folderH.Delete)
	folders.Get("/:id/media", folderH.ListMedia)
	folders.Post("/:id/media", folderH.UploadMedia)
	folders.Delete("/:id/media/:mediaId", folderH.DeleteMedia)

	// Quizzes
	quizzes := api.Group("/quizzes")
	quizzes.Get("/", quizH.List)
	quizzes.Post("/", quizH.Create)
	quizzes.Get("/:id", quizH.Get)
	quizzes.Put("/:id", quizH.Update)
	quizzes.Delete("/:id", quizH.Delete)
	quizzes.Get("/:id/stats", quizH.GetStats)
	quizzes.Post("/:id/stats", quizH.CreateStat)

	// Serve Svelte SPA for all non-API routes
	app.Static("/", "./public")
	app.Get("*", func(c *fiber.Ctx) error {
		return c.SendFile("./public/index.html")
	})
}
