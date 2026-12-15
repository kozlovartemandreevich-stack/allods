# Сборка нативных приложений AgainROM для Android (.apk) и iPadOS/iOS (.ipa)

## Что адаптировано
1. **Мобильная точка входа (`mobile/againrommobile/mobile.go`):**
   - Использует официальный `ebitenmobile.SetGame` (нативный ARM64 + OpenGL ES / Metal, без тормозов WebAssembly и западания звука).
   - Если оригинальные `.RES` файлы ещё не скопированы на устройство, приложение не падает, а показывает экран-инструкцию с точным путём и пересканирует папку по тапу.
2. **Нативное тач-управление (`pkg/ui/touch_mobile.go`):**
   - **1 палец тап / перетаскивание** — ЛКМ (или ПКМ при переключении режима).
   - **2 пальца тап** или **долгое нажатие (~380 мс)** — ПКМ (идти / атаковать / отменить).
   - Сворачиваемая боковая панель кнопок: `LMB/RMB`, `PAUSE`, `MENU (Esc)`, `INV (I)`, `MAG (B)`, `ENTER`.
3. **Масштабирование (`pkg/ui/devicescale.go`):**
   - Внутренний буфер на Android и iOS ограничен шириной до `1280px` при `scale = 1`, чтобы элементы интерфейса не становились микроскопическими на 3x экранах.

## Как получить готовые `.apk` и `.ipa` (через GitHub Actions, бесплатно)
Поскольку сборка `.ipa` требует macOS + Xcode, а Android — Android SDK + NDK, в проекте настроен готовый workflow `.github/workflows/build-mobile.yml`:
1. Создайте (можно **приватный**) репозиторий на GitHub и отправьте туда папку `engine` (без папки `game/rom2`!).
2. Откройте вкладку **Actions → Build Android APK & iOS/iPadOS IPA → Run workflow**.
3. Через 5–8 минут в разделе **Artifacts** появятся два готовых файла:
   - **`AgainROM-Android.apk`** — устанавливается напрямую на Android.
   - **`AgainROM-iPadOS.ipa`** — устанавливается на iPad/iPhone через **Sideloadly**, **AltStore**, **SideStore** или **TrollStore**.

## Куда положить файлы игры (из папки `game/rom2`)
Нужные файлы: `MAIN.RES`, `GRAPHICS.RES`, `SCENARIO.RES`, `WORLD.RES`, `MOVIES.RES`, `ALLODS2.EXE`, `SCENARIO.DLL` (+ опционально `SFX.RES`, `PATCH.RES`, `SPEECH.RES`, `MUSIC.RES`, `VIDEO.RES`).

- **На Android:** подключите телефон/планшет по USB (или откройте файловый менеджер) и скопируйте файлы в:
  `Android/data/com.againrom.allods2/files/rom2/`
  *(папка создаётся автоматически при первом запуске игры; сохранения лежат рядом в `files/saves/`)*.
- **На iPad / iPhone:** откройте стандартное приложение **«Файлы» → «На моём iPad» → «Аллоды II» → `rom2`** и скопируйте туда файлы игры *(сохранения автоматически пишутся в `saves/`)*.
