package pl.iamtheswarm.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.ConnectivityManager
import android.net.Network
import android.os.Build

/** Android: „połączono z siecią” (także gdy aplikacja nie działa). */
class NetReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val net: Network? = if (Build.VERSION.SDK_INT >= 33) {
            intent.getParcelableExtra(ConnectivityManager.EXTRA_NETWORK, Network::class.java)
        } else {
            @Suppress("DEPRECATION") intent.getParcelableExtra(ConnectivityManager.EXTRA_NETWORK)
        }
        AutoJoin.onTrigger(context, "net:" + (net?.toString() ?: "?"))
    }
}
