package pl.iamtheswarm.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Start roju po uruchomieniu telefonu lub aktualizacji aplikacji (jeśli włączone). */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val auto = context.getSharedPreferences(MainActivity.PREFS, Context.MODE_PRIVATE).getBoolean("autostart", true)
        if (!auto) return
        if (intent.action == Intent.ACTION_BOOT_COMPLETED || intent.action == Intent.ACTION_MY_PACKAGE_REPLACED) {
            try { SwarmService.start(context) } catch (_: Exception) {}
        }
    }
}
