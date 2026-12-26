package com.leakyledger.client

import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.leakyledger.client.ui.LeakyApp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private val vm: AppViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
        )
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) handleLink(intent)

        // While the app is in front, keep an eye on the board: a solve made from
        // a laptop (curl, a proxy, the web app) should celebrate here too.
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.RESUMED) {
                while (true) {
                    delay(8000)
                    vm.poll()
                }
            }
        }

        setContent { LeakyApp(vm) }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleLink(intent)
    }

    // VULN: the leakyledger:// scheme is exported and browsable, and "pay" is
    // acted on at once, so any app or web page can make this one send money.
    private fun handleLink(intent: Intent?) {
        val uri = intent?.data ?: return
        if (uri.scheme != "leakyledger") return
        when (uri.host) {
            "pay" -> vm.deepLinkPay(
                to = uri.getQueryParameter("to"),
                amountNaira = uri.getQueryParameter("amount"),
                note = uri.getQueryParameter("note"),
            )
            "join" -> uri.getQueryParameter("code")?.let { vm.joinSandbox(it) }
        }
    }
}
