package pl.iamtheswarm.app

import android.Manifest
import android.annotation.SuppressLint
import android.app.Activity
import android.app.AlertDialog
import android.content.ContentValues
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.os.PowerManager
import android.provider.MediaStore
import android.provider.Settings
import android.view.Menu
import android.view.MenuItem
import android.webkit.JavascriptInterface
import android.webkit.PermissionRequest
import android.webkit.URLUtil
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.TextView
import android.widget.Toast
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning
import org.json.JSONObject
import java.io.File
import java.net.HttpURLConnection
import java.net.URL

/**
 * Okno aplikacji: panel roju (ten sam co w przeglądarce) w WebView,
 * plus menu z ustawieniami systemowymi potrzebnymi do pracy w tle.
 */
class MainActivity : Activity() {

    private lateinit var web: WebView
    private lateinit var splash: TextView
    private var fileCallback: ValueCallback<Array<Uri>>? = null
    private val ui = Handler(Looper.getMainLooper())
    private val panel = "http://127.0.0.1:${SwarmService.PORT}/"
    private var pendingJoin: String? = null
    private var pendingTool: File? = null
    private var pendingPerm: PermissionRequest? = null

    companion object {
        const val REQ_FILE = 11
        const val REQ_NOTIF = 12
        const val REQ_CAM = 13
        const val REQ_TOOL = 14
        const val PREFS = "swarm"
    }

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        savedInstanceState?.getString("toolExport")?.let { name ->
            if (File(name).name == name) pendingTool = File(filesDir, "swarm/tool-exports/$name")
        }
        splash = TextView(this).apply {
            text = "I am THE SWARM\n\nUruchamianie roju…"
            textSize = 20f
            setTextColor(Color.parseColor("#D9C8F0"))
            setBackgroundColor(Color.parseColor("#0B0710"))
            gravity = android.view.Gravity.CENTER
        }
        setContentView(splash)

        web = WebView(this).apply {
            setBackgroundColor(Color.parseColor("#0B0710"))
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.mediaPlaybackRequiresUserGesture = true
            settings.allowFileAccess = false
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, req: WebResourceRequest): Boolean {
                    val u = req.url
                    if (u.host == "127.0.0.1" || u.host == "localhost") return false
                    // linki zewnętrzne (np. Hugging Face) – w przeglądarce
                    try { startActivity(Intent(Intent.ACTION_VIEW, u)) } catch (_: Exception) {}
                    return true
                }
            }
            webChromeClient = object : WebChromeClient() {
                // aparat dla skanera kodów QR w panelu
                override fun onPermissionRequest(request: PermissionRequest) {
                    if (PermissionRequest.RESOURCE_VIDEO_CAPTURE !in request.resources) { request.deny(); return }
                    if (checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
                        request.grant(arrayOf(PermissionRequest.RESOURCE_VIDEO_CAPTURE))
                    } else {
                        pendingPerm = request
                        requestPermissions(arrayOf(Manifest.permission.CAMERA), REQ_CAM)
                    }
                }
                override fun onShowFileChooser(v: WebView, cb: ValueCallback<Array<Uri>>, p: FileChooserParams): Boolean {
                    fileCallback?.onReceiveValue(null)
                    fileCallback = cb
                    return try {
                        @Suppress("DEPRECATION")
                        startActivityForResult(p.createIntent(), REQ_FILE); true
                    } catch (e: Exception) {
                        fileCallback = null; false
                    }
                }
            }
            // most dla panelu: natywny skaner kodów QR roju
            addJavascriptInterface(object {
                @JavascriptInterface
                fun scanQR() { ui.post { nativeScan() } }
                @JavascriptInterface
                fun isApp(): Boolean = true
                @JavascriptInterface
                fun saveToolDocument(name: String) {
                    ui.post { chooseToolDocument(name) }
                }
            }, "SwarmApp")
            setDownloadListener { url, _, disposition, mime, _ ->
                downloadToPublic(url, URLUtil.guessFileName(url, disposition, mime), mime)
            }
        }

        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), REQ_NOTIF)
        }
        pendingJoin = joinFrom(intent)
        AutoJoin.register(this) // start po połączeniu z Wi‑Fi (wg ustawienia urządzenia)
        SwarmService.start(this)
        waitForPanel()
        firstRunHints()
    }

    private fun waitForPanel() {
        Thread {
            var ok = false
            for (i in 0 until 120) {
                try {
                    val c = URL(panel + "api/hello").openConnection() as HttpURLConnection
                    c.connectTimeout = 800; c.readTimeout = 1500
                    ok = c.responseCode == 200
                    c.disconnect()
                } catch (_: Exception) {}
                if (ok) break
                Thread.sleep(500)
            }
            ui.post {
                if (ok) {
                    setContentView(web)
                    web.loadUrl(panelUrl())
                } else {
                    splash.text = "Rdzeń roju nie odpowiada.\n\nMenu → Dziennik pokaże przyczynę."
                }
            }
        }.start()
    }

    /** Skanowanie kodu QR roju (Usługi Google Play – działa bez uprawnienia do aparatu). */
    private fun nativeScan() {
        val opts = GmsBarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_QR_CODE).build()
        GmsBarcodeScanning.getClient(this, opts).startScan()
            .addOnSuccessListener { b ->
                val raw = b.rawValue ?: ""
                web.evaluateJavascript("window.onNativeQR && window.onNativeQR(" + JSONObject.quote(raw) + ")", null)
            }
            .addOnFailureListener { e ->
                web.evaluateJavascript("window.onNativeQRError && window.onNativeQRError(" + JSONObject.quote(e.message ?: "błąd skanera") + ")", null)
            }
    }

    /** Kod QR roju (iamtheswarm://join?...) przekazany przez aparat lub link. */
    private fun joinFrom(i: Intent?): String? {
        val d = i?.data ?: return null
        return if (d.scheme == "iamtheswarm") d.toString() else null
    }

    /** Działanie wykonywane przez panel (po zalogowaniu): aktualizacja, odłączenie od roju. */
    private fun panelAction(a: String) {
        if (web.parent != null) web.loadUrl("$panel#$a") else Toast.makeText(this, "Panel jeszcze się uruchamia", Toast.LENGTH_SHORT).show()
    }

    private fun panelUrl(): String {
        val j = pendingJoin ?: return panel
        pendingJoin = null
        return panel + "#join=" + Uri.encode(j)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        val j = joinFrom(intent) ?: return
        pendingJoin = j
        if (web.parent != null) web.loadUrl(panelUrl())
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == REQ_CAM) {
            val p = pendingPerm ?: return
            pendingPerm = null
            if (grantResults.isNotEmpty() && grantResults[0] == PackageManager.PERMISSION_GRANTED) p.grant(arrayOf(PermissionRequest.RESOURCE_VIDEO_CAPTURE)) else p.deny()
        }
    }

    private fun firstRunHints() {
        val prefs = getSharedPreferences(PREFS, MODE_PRIVATE)
        if (prefs.getBoolean("hinted", false)) return
        prefs.edit().putBoolean("hinted", true).apply()
        val fileHint = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            "• (opcjonalnie) zezwól na dostęp do plików – wtedy wyniki i modele trafią do folderu „Swarm” w pamięci telefonu."
        } else {
            "• na Androidzie 10 modele i wyniki są domyślnie w folderze aplikacji. Wybierz „Pliki”, aby zobaczyć ścieżkę."
        }
        AlertDialog.Builder(this)
            .setTitle("Praca w tle")
            .setMessage(
                "Żeby telefon mógł liczyć dla roju także przy wygaszonym ekranie:\n\n" +
                "• zezwól na pracę bez optymalizacji baterii,\n" +
                fileHint + "\n\n" +
                "Obie opcje są też w menu (⋮)."
            )
            .setPositiveButton("Bateria") { _, _ -> askBattery() }
            .setNeutralButton("Pliki") { _, _ -> askFiles() }
            .setNegativeButton("Później", null)
            .show()
    }

    @SuppressLint("BatteryLife")
    private fun askBattery() {
        val pm = getSystemService(PowerManager::class.java)
        if (pm.isIgnoringBatteryOptimizations(packageName)) {
            toast("Optymalizacja baterii jest już wyłączona"); return
        }
        try {
            startActivity(Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:$packageName")))
        } catch (_: Exception) {
            startActivity(Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS))
        }
    }

    private fun askFiles() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) {
            AlertDialog.Builder(this)
                .setTitle("Domyślny folder na Androidzie 10")
                .setMessage(SwarmService.defaultBase(this))
                .setPositiveButton(android.R.string.ok, null)
                .show()
            return
        }
        if (Environment.isExternalStorageManager()) {
            toast("Dostęp do plików już jest"); return
        }
        try {
            startActivity(Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION, Uri.parse("package:$packageName")))
        } catch (_: Exception) {
            startActivity(Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION))
        }
        toast("Po nadaniu dostępu zmień foldery w panelu: Urządzenia → Ustawienia (np. /storage/emulated/0/Swarm)")
    }

    /** Pobieranie z panelu (np. utwór z czatu) do folderu Pobrane/Swarm. */
    private fun downloadToPublic(url: String, name: String, mime: String?) {
        toast("Pobieranie: $name")
        Thread {
            try {
                val values = ContentValues().apply {
                    put(MediaStore.Downloads.DISPLAY_NAME, name)
                    put(MediaStore.Downloads.MIME_TYPE, mime ?: "application/octet-stream")
                    put(MediaStore.Downloads.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS + "/Swarm")
                }
                val uri = contentResolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, values)
                    ?: throw Exception("brak miejsca zapisu")
                val c = URL(url).openConnection() as HttpURLConnection
                c.inputStream.use { inp -> contentResolver.openOutputStream(uri)!!.use { out -> inp.copyTo(out) } }
                ui.post { toast("Zapisano w Pobrane/Swarm: $name") }
            } catch (e: Exception) {
                ui.post { toast("Nie udało się pobrać: ${e.message}") }
            }
        }.start()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        pendingTool?.let { outState.putString("toolExport", it.name) }
        super.onSaveInstanceState(outState)
    }

    private fun chooseToolDocument(name: String) {
        if (web.url?.startsWith(panel) != true ||
            !Regex("""swarm-[A-Za-z0-9_.-]{1,96}-[0-9]+\.(zip|json)""").matches(name)) return
        val source = File(filesDir, "swarm/tool-exports/$name")
        if (!source.isFile) return
        if (pendingTool != null) {
            Toast.makeText(this, "Dokończ poprzedni zapis", Toast.LENGTH_LONG).show()
            return
        }
        pendingTool = source
        try {
            val intent = Intent(Intent.ACTION_CREATE_DOCUMENT).apply {
                addCategory(Intent.CATEGORY_OPENABLE)
                type = if (name.endsWith(".zip")) "application/zip" else "application/json"
                putExtra(Intent.EXTRA_TITLE, name)
            }
            @Suppress("DEPRECATION")
            startActivityForResult(intent, REQ_TOOL)
        } catch (e: Exception) {
            pendingTool = null
            source.delete()
            Toast.makeText(this, e.message, Toast.LENGTH_LONG).show()
        }
    }

    private fun finishToolDocument(uri: Uri?) {
        val source = pendingTool ?: return
        pendingTool = null
        if (uri == null) {
            source.delete()
            return
        }
        Thread {
            val result = try {
                source.inputStream().use { input ->
                    checkNotNull(contentResolver.openOutputStream(uri, "wt")).use { output ->
                        input.copyTo(output)
                    }
                }
                "✓ " + source.name
            } catch (e: Exception) {
                "Błąd zapisu: " + e.message
            } finally {
                source.delete()
            }
            ui.post { Toast.makeText(this, result, Toast.LENGTH_LONG).show() }
        }.start()
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode == REQ_TOOL) {
            finishToolDocument(if (resultCode == RESULT_OK) data?.data else null)
            return
        }
        if (requestCode == REQ_FILE) {
            fileCallback?.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(resultCode, data))
            fileCallback = null
            return
        }
        @Suppress("DEPRECATION")
        super.onActivityResult(requestCode, resultCode, data)
    }

    // ---------- menu ----------

    override fun onResume() {
        super.onResume()
        Updater.writeCaps(this) // np. po włączeniu zgody w ustawieniach – koordynator widzi to od razu
        // aktualizacja czeka na potwierdzenie (np. przy wyłączonych powiadomieniach) – okno systemu od razu
        Updater.pendingConfirm?.let { i ->
            Updater.pendingConfirm = null
            try { startActivity(i) } catch (_: Exception) {}
        }
    }

    override fun onCreateOptionsMenu(menu: Menu): Boolean {
        menu.add(0, 1, 0, "Odśwież panel")
        menu.add(0, 2, 0, "Bez optymalizacji baterii")
        menu.add(0, 3, 0, if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R)
            "Dostęp do plików (folder Swarm)" else "Domyślny folder Swarm")
        menu.add(0, 4, 0, "Uruchamiaj samo (start telefonu, Wi‑Fi)").apply {
            isCheckable = true
            isChecked = getSharedPreferences(PREFS, MODE_PRIVATE).getBoolean("autostart", true)
        }
        menu.add(0, 5, 0, "Dziennik rdzenia")
        menu.add(0, 8, 0, "⬆ Aktualizuj to urządzenie")
        menu.add(0, 9, 0, "⬆ Aktualizuj cały rój (po kolei)")
        menu.add(0, 10, 0, "Odłącz od roju…")
        menu.add(0, 6, 0, "Zamknij (zapyta ponownie po połączeniu z Wi‑Fi)")
        menu.add(0, 7, 0, "Wyłącz udział w roju (do ręcznego uruchomienia)")
        return true
    }

    override fun onOptionsItemSelected(item: MenuItem): Boolean {
        when (item.itemId) {
            1 -> { if (web.parent != null) web.reload() else waitForPanel() }
            2 -> askBattery()
            3 -> askFiles()
            4 -> {
                val v = !item.isChecked
                item.isChecked = v
                getSharedPreferences(PREFS, MODE_PRIVATE).edit().putBoolean("autostart", v).apply()
            }
            5 -> showLog()
            6 -> { SwarmService.stop(this); finishAndRemoveTask() }
            8 -> panelAction("update=self")
            9 -> panelAction("update=all")
            10 -> panelAction("leave")
            7 -> {
                getSharedPreferences(PREFS, MODE_PRIVATE).edit().putBoolean("autostart", false).apply()
                SwarmService.stop(this); finishAndRemoveTask()
            }
        }
        return true
    }

    private fun showLog() {
        val f = SwarmService.logFile(this)
        val text = if (f.exists()) f.readLines().takeLast(250).joinToString("\n") else "(pusty)"
        val tv = TextView(this).apply {
            this.text = text; textSize = 11f; setTextIsSelectable(true); setPadding(24, 24, 24, 24)
            typeface = android.graphics.Typeface.MONOSPACE
        }
        val sv = android.widget.ScrollView(this).apply { addView(tv); post { fullScroll(android.view.View.FOCUS_DOWN) } }
        AlertDialog.Builder(this).setTitle("Dziennik rdzenia").setView(sv).setPositiveButton("Zamknij", null).show()
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        if (web.parent != null && web.canGoBack()) web.goBack()
        else moveTaskToBack(true) // rój działa dalej w tle
    }

    private fun toast(s: String) = Toast.makeText(this, s, Toast.LENGTH_LONG).show()
}
