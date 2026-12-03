package pl.iamtheswarm.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Przycisk „Nie teraz” w powiadomieniu – telefon zostaje poza rojem do następnego połączenia z Wi‑Fi. */
class WakeActionReceiver : BroadcastReceiver() {
    companion object { const val ACTION_DECLINE = "pl.iamtheswarm.app.DECLINE_JOIN" }

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action == ACTION_DECLINE) {
            WakeJobService.stopWake(context)
            AutoJoin.cancelNotification(context)
        }
    }
}
