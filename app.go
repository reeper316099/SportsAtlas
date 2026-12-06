package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/reeper316099/SportsAtlas/content"
	"github.com/reeper316099/SportsAtlas/internal/appinfo"
	"github.com/reeper316099/SportsAtlas/internal/data"
	"github.com/reeper316099/SportsAtlas/internal/export"
	"github.com/reeper316099/SportsAtlas/internal/guide"
	"github.com/reeper316099/SportsAtlas/internal/model"
	"github.com/reeper316099/SportsAtlas/internal/prefs"
	"github.com/reeper316099/SportsAtlas/internal/views"
)

// App is the object whose exported methods the frontend can call (Wails "binding").
// Everything is loaded once at start; the methods only read, so they are safe to call at once.
type App struct {
	guides   []guide.Sport
	schedule views.Schedule
	season   *model.Season
	ctx      context.Context // set at startup; Wails dialogs need it
}

// Info is what the frontend needs to draw the shell.
type Info struct {
	Name       string `json:"name"`
	Disclaimer string `json:"disclaimer"`
	Demo       bool   `json:"demo"`
}

// NewApp loads the built-in guides and dataset, failing loudly if either is broken.
func NewApp() (*App, error) {
	guides, err := guide.Load(content.Files)
	if err != nil {
		return nil, fmt.Errorf("load guides: %w", err)
	}
	// Football is the main guide, so it comes first; the others stay in name order.
	slices.SortStableFunc(guides, func(x, y guide.Sport) int {
		switch {
		case x.ID == "football":
			return -1
		case y.ID == "football":
			return 1
		}
		return 0
	})
	season, err := data.Embedded()
	if err != nil {
		return nil, fmt.Errorf("load season: %w", err)
	}
	return &App{guides: guides, schedule: views.NewSchedule(season), season: season}, nil
}

// Info returns the app name, disclaimer and whether this build holds made-up data.
func (a *App) Info() Info {
	return Info{Name: appinfo.AppName, Disclaimer: appinfo.Disclaimer, Demo: a.schedule.Demo}
}

// Guides returns every sport guide with its glossary.
func (a *App) Guides() []GuidePayload {
	out := make([]GuidePayload, 0, len(a.guides))
	for _, sport := range a.guides {
		// The diagram was checked to exist by the content tests; a missing one shows its text.
		diagram, err := fs.ReadFile(content.Files, "diagrams/"+sport.Field.DiagramID+".svg")
		if err != nil {
			log.Printf("diagram for %s: %v", sport.ID, err)
		}
		out = append(out, GuidePayload{Sport: sport, Terms: sport.Glossary, Diagram: string(diagram)})
	}
	return out
}

// GuidePayload is one guide plus the parts stored in other files.
type GuidePayload struct {
	Sport   guide.Sport  `json:"sport"`
	Terms   []guide.Term `json:"terms"`
	Diagram string       `json:"diagram"`
}

// Schedule returns the season schedule.
func (a *App) Schedule() views.Schedule { return a.schedule }

// Game returns everything the game viewer draws for one game.
func (a *App) Game(id int) (views.Game, error) {
	game, ok := views.NewGame(a.season, id)
	if !ok {
		return views.Game{}, errors.New("unknown game")
	}
	return game, nil
}

// Highlights returns the season highlights board.
func (a *App) Highlights() []views.Card { return views.NewHighlights(a.season) }

// Players returns the team's players and their numbers.
func (a *App) Players() []views.Player { return views.NewPlayers(a.season) }

// Search finds glossary terms.
func (a *App) Search(query string) []guide.Hit {
	if hits := guide.Search(a.guides, query); hits != nil {
		return hits
	}
	return []guide.Hit{}
}

// QuizResult is the graded quiz.
type QuizResult struct {
	Score   int            `json:"score"`
	Results []guide.Graded `json:"results"`
}

// Grade scores a quiz; chosen holds one choice index per question, -1 for skipped.
func (a *App) Grade(sportID string, chosen []int) (QuizResult, error) {
	i := slices.IndexFunc(a.guides, func(s guide.Sport) bool { return s.ID == sportID })
	if i < 0 {
		return QuizResult{}, errors.New("unknown sport")
	}
	results, score, err := guide.Grade(a.guides[i].Quiz, chosen)
	if err != nil {
		return QuizResult{}, fmt.Errorf("grade quiz: %w", err)
	}
	return QuizResult{Score: score, Results: results}, nil
}

// startup keeps the context Wails hands over.
func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// cheatSheet renders the page for one sport.
func (a *App) cheatSheet(sportID string) ([]byte, error) {
	i := slices.IndexFunc(a.guides, func(s guide.Sport) bool { return s.ID == sportID })
	if i < 0 {
		return nil, errors.New("unknown sport")
	}
	page, err := export.CheatSheet(&a.guides[i], appinfo.Disclaimer)
	if err != nil {
		return nil, fmt.Errorf("export: %w", err)
	}
	return page, nil
}

// ExportCheatSheet asks where to save a sport's cheat sheet and writes it there. It returns
// the chosen path, or an empty string if the user cancelled.
func (a *App) ExportCheatSheet(sportID string) (string, error) {
	page, err := a.cheatSheet(sportID)
	if err != nil {
		return "", err
	}
	// Only the user chooses the path; sportID is known to be one of ours by now.
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: sportID + "-cheat-sheet.html",
		Filters:         []runtime.FileFilter{{DisplayName: "Web page (*.html)", Pattern: "*.html"}},
	})
	if err != nil {
		return "", fmt.Errorf("save dialog: %w", err)
	}
	if path == "" {
		return "", nil
	}
	if err := os.WriteFile(path, page, 0o600); err != nil {
		return "", fmt.Errorf("save cheat sheet: %w", err)
	}
	return path, nil
}

// saveWindow remembers the window size just before closing; failing must not block quitting.
func saveWindow(ctx context.Context, path string) bool {
	// A full-screen size is the display's, not one to reopen with, so keep the last one.
	if runtime.WindowIsFullscreen(ctx) {
		return false
	}
	width, height := runtime.WindowGetSize(ctx)
	if err := prefs.Save(path, prefs.Window{Width: width, Height: height}); err != nil {
		log.Print(err)
	}
	return false // false means "do not prevent closing"
}
