import UIKit
import AVFoundation
import Againrommobile

@main
class AppDelegate: UIResponder, UIApplicationDelegate {
    var window: UIWindow?

    private func configureAudioSession() {
        let session = AVAudioSession.sharedInstance()
        try? session.setCategory(.playback, mode: .default, options: [.mixWithOthers])
        try? session.setActive(true)
    }

    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
    ) -> Bool {
        configureAudioSession()
        application.isIdleTimerDisabled = true

        let fm = FileManager.default
        let docs = fm.urls(for: .documentDirectory, in: .userDomainMask).first!
        let assetsDir = docs.appendingPathComponent("rom2", isDirectory: true)
        let savesDir = docs.appendingPathComponent("saves", isDirectory: true)
        try? fm.createDirectory(at: assetsDir, withIntermediateDirectories: true)
        try? fm.createDirectory(at: savesDir, withIntermediateDirectories: true)

        // Создаём файл-памятку, чтобы папка сразу появилась в приложении «Файлы» на iPad
        let readme = assetsDir.appendingPathComponent("PUT_ALLODS2_FILES_HERE.txt")
        if !fm.fileExists(atPath: readme.path) {
            let note = "Скопируйте сюда файлы Аллодов II: MAIN.RES, GRAPHICS.RES, SCENARIO.RES, WORLD.RES, MOVIES.RES, ALLODS2.EXE, SCENARIO.DLL, SFX.RES, PATCH.RES (и опционально SPEECH.RES, MUSIC.RES, VIDEO.RES)."
            try? note.data(using: .utf8)?.write(to: readme)
        }

        AgainrommobileInit(assetsDir.path, savesDir.path)

        let win = UIWindow(frame: UIScreen.main.bounds)
        let vc = GameViewController()
        win.rootViewController = vc
        win.makeKeyAndVisible()
        self.window = win
        return true
    }

    func applicationWillResignActive(_ application: UIApplication) {
        AgainrommobileFlush()
        (window?.rootViewController as? GameViewController)?.suspendGame()
    }

    func applicationDidEnterBackground(_ application: UIApplication) {
        AgainrommobileFlush()
    }

    func applicationDidBecomeActive(_ application: UIApplication) {
        configureAudioSession()
        (window?.rootViewController as? GameViewController)?.resumeGame()
    }
}

class GameViewController: AgainrommobileEbitenViewController {
    override var prefersStatusBarHidden: Bool { true }
    override var prefersHomeIndicatorAutoHidden: Bool { true }
    override var preferredScreenEdgesDeferringSystemGestures: UIRectEdge { .all }
    override var supportedInterfaceOrientations: UIInterfaceOrientationMask { .landscape }
}
