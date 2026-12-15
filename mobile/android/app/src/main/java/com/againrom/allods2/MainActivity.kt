package com.againrom.allods2

import android.os.Build
import android.os.Bundle
import android.view.View
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.view.WindowManager
import androidx.appcompat.app.AppCompatActivity
import com.againrom.allods2.mobile.againrommobile.Againrommobile
import com.againrom.allods2.mobile.againrommobile.EbitenView
import java.io.File

class MainActivity : AppCompatActivity() {
    private var ebitenView: EbitenView? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        // Папка для файлов игры доступна пользователю без спецразрешений:
        // Android/data/com.againrom.allods2/files/rom2
        val baseDir = getExternalFilesDir(null) ?: filesDir
        val assetsDir = File(baseDir, "rom2").apply { mkdirs() }
        val savesDir = File(baseDir, "saves").apply { mkdirs() }

        Againrommobile.init(assetsDir.absolutePath, savesDir.absolutePath)

        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes.layoutInDisplayCutoutMode =
                WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
        }

        val view = EbitenView(this)
        ebitenView = view
        setContentView(view)
        hideSystemUI()
    }

    override fun onResume() {
        super.onResume()
        ebitenView?.resumeGame()
        hideSystemUI()
    }

    override fun onPause() {
        super.onPause()
        ebitenView?.suspendGame()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) hideSystemUI()
    }

    private fun hideSystemUI() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            window.setDecorFitsSystemWindows(false)
            window.insetsController?.let { controller ->
                controller.hide(WindowInsets.Type.statusBars() or WindowInsets.Type.navigationBars())
                controller.systemBarsBehavior =
                    WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
            }
        } else {
            @Suppress("DEPRECATION")
            window.decorView.systemUiVisibility = (
                View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                    or View.SYSTEM_UI_FLAG_FULLSCREEN
                    or View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    or View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    or View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                    or View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
            )
        }
    }
}
