package pl.iamtheswarm.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Po uruchomieniu telefonu / aktualizacji aplikacji: rejestracja „połączono z Wi‑Fi” i dołączanie wg ustawienia. */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED && intent.action != Intent.ACTION_MY_PACKAGE_REPLACED) return
        AutoJoin.register(context)
        AutoJoin.onTrigger(context, if (intent.action == Intent.ACTION_BOOT_COMPLETED) "boot:" + System.currentTimeMillis() else "update")
    }
}
