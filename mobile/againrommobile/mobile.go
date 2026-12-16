// Package againrommobile — мобильная точка входа AgainROM для ebitenmobile bind
// (Android .aar / .apk и iOS/iPadOS .xcframework / .ipa).
package againrommobile

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/mobile"

	"againrom/pkg/game"
	"againrom/pkg/sim"
	"againrom/pkg/ui"
)

var (
	initOnce sync.Once
	shell    = &mobileShell{}
)

// Init настраивает пути к ресурсам и сохранениям и регистрирует игру в ebitenmobile.
// Вызывается один раз из MainActivity (Android) или AppDelegate (iOS/iPadOS)
// до создания EbitenView / MobileEbitenViewController.
func Init(assetsDir, savesDir string) {
	initOnce.Do(func() {
		// Защита от iOS jetsam (OOM-вылетов на iPad с 4 ГБ RAM)
		debug.SetGCPercent(75)
		debug.SetMemoryLimit(768 << 20)
		// По умолчанию включаем автоатаку видимых врагов и HD-детализацию персонажей (с седыми волосами магу)
		sim.SetAutoAttackVisible(true)
		game.SetHDCharacters(true)
		shell.configure(assetsDir, savesDir)
		mobile.SetGame(shell)
	})
}

// Flush сохраняет фоновые данные при сворачивании приложения на iOS/Android
// и сбрасывает активные касания, чтобы после возврата управление не залипало.
func Flush() {
	ui.ResetMobileTouch()
	shell.mu.Lock()
	app := shell.app
	shell.mu.Unlock()
	if app != nil {
		app.FlushBackground()
	}
}

// Reload позволяет пересканировать папку ресурсов после того, как пользователь
// скопировал файлы игры на устройство.
func Reload() {
	shell.tryLoad()
}

// Dummy — служебная функция, которую требует gomobile/ebitenmobile для генерации
// корректных биндингов, если вызывающая сторона обращается к пакету.
func Dummy() {}

type mobileShell struct {
	mu        sync.Mutex
	assetsDir string
	savesDir  string
	app       *ui.App
	status    string
	missing   []string
	winW      int
	winH      int
}

var requiredFiles = []string{
	"MAIN.RES",
	"GRAPHICS.RES",
	"SCENARIO.RES",
	"WORLD.RES",
	"MOVIES.RES",
}

func (s *mobileShell) configure(assetsDir, savesDir string) {
	s.mu.Lock()
	s.assetsDir = assetsDir
	s.savesDir = savesDir
	s.mu.Unlock()
	_ = os.MkdirAll(assetsDir, 0o755)
	_ = os.MkdirAll(savesDir, 0o755)
	s.tryLoad()
}

func findMissing(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return append([]string(nil), requiredFiles...)
	}
	have := make(map[string]bool, len(entries))
	for _, e := range entries {
		have[strings.ToUpper(e.Name())] = true
	}
	var miss []string
	for _, f := range requiredFiles {
		if !have[f] {
			miss = append(miss, f)
		}
	}
	return miss
}

func (s *mobileShell) tryLoad() {
	s.mu.Lock()
	assetsDir := s.assetsDir
	savesDir := s.savesDir
	s.mu.Unlock()

	miss := findMissing(assetsDir)
	if len(miss) > 0 {
		s.mu.Lock()
		s.app = nil
		s.missing = miss
		s.status = "Game files not found. Copy Allods II files into the app folder and tap the screen."
		s.mu.Unlock()
		return
	}

	game.SetSoundOptions(game.SoundOptions{Enabled: true, Volume: 100})
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	// Мягкое ядро Mitchell-Netravali (в связке с xBR-шейдером на Metal GPU)
	ui.SetWindowKernel(true)
	front, err := game.NewFrontEnd(assetsDir)
	if err != nil {
		s.mu.Lock()
		s.app = nil
		s.missing = nil
		s.status = fmt.Sprintf("Failed to load game data: %v", err)
		s.mu.Unlock()
		return
	}
	// Отключаем диагностические крестики разработчика (Objects/Units/Statics)
	front.Markers = game.Markers{}
	// Плавная регенерация полосок здоровья/маны
	front.SetSmoothRegen(true)

	app := front.App("Allods II (AgainROM)")
	front.ConfigureSaveSeams(app, game.SaveStore{Dir: savesDir}, game.OriginalStore{Dir: assetsDir}, nil)
	front.ConfigureCharacters(app, game.CharacterStore{Dir: filepath.Join(savesDir, "characters")})
	if !front.Base().Profile.Limits.NoCharacterGeneration {
		mission := front.NewGameMission()
		begin := front.NewGameBegin(mission)
		app.SetNewGameChargen(func() *ui.ChargenEntry {
			return &ui.ChargenEntry{Model: ui.NewChargen(front.ChargenSetup()), Begin: begin}
		})
	}

	s.mu.Lock()
	s.app = app
	s.missing = nil
	s.status = "OK"
	s.mu.Unlock()
}

func (s *mobileShell) Update() error {
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		err := app.Update()
		// На iOS/Android возврат ebiten.Termination навсегда замораживает
		// игровой цикл на последнем кадре — перехватываем его и остаёмся в игре.
		if errors.Is(err, ebiten.Termination) {
			return nil
		}
		return err
	}
	// Тап по экрану-инструкции перепроверяет наличие файлов игры
	if len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		s.tryLoad()
	}
	return nil
}

func (s *mobileShell) Draw(screen *ebiten.Image) {
	s.mu.Lock()
	app := s.app
	status := s.status
	assetsDir := s.assetsDir
	missing := append([]string(nil), s.missing...)
	s.mu.Unlock()

	if app != nil {
		app.Draw(screen)
		return
	}

	screen.Fill(color.RGBA{R: 16, G: 13, B: 10, A: 255})
	var b strings.Builder
	b.WriteString("ALLODS II: RAGE OF MAGES II (AgainROM Mobile)\n")
	b.WriteString("=============================================\n\n")
	b.WriteString(status + "\n\n")
	b.WriteString("Expected folder:\n  " + assetsDir + "\n\n")
	if len(missing) > 0 {
		b.WriteString("Missing required files:\n")
		for _, f := range missing {
			b.WriteString("  - " + f + "\n")
		}
		b.WriteString("\nFor Allods II also include: ALLODS2.EXE, SCENARIO.DLL\n")
		b.WriteString("Optional: SFX.RES, SPEECH.RES, MUSIC.RES, VIDEO.RES, PATCH.RES\n")
	}
	b.WriteString("\nTap anywhere on the screen to rescan.")
	ebitenutil.DebugPrintAt(screen, b.String(), 28, 28)
}

func (s *mobileShell) Layout(outsideWidth, outsideHeight int) (int, int) {
	s.mu.Lock()
	app := s.app
	s.winW, s.winH = outsideWidth, outsideHeight
	s.mu.Unlock()
	if app != nil {
		return app.Layout(outsideWidth, outsideHeight)
	}
	if outsideWidth <= 0 || outsideHeight <= 0 {
		return 800, 600
	}
	return outsideWidth, outsideHeight
}

func (s *mobileShell) LayoutF(outsideW, outsideH float64) (float64, float64) {
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		return app.LayoutF(outsideW, outsideH)
	}
	if outsideW <= 0 || outsideH <= 0 {
		return 800, 600
	}
	return outsideW, outsideH
}
