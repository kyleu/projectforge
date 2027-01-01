package {{{ .Info.JavaPackage }}}

import android.os.Bundle
import android.util.Log
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.appcompat.app.AppCompatActivity
import android.content.Intent
import android.net.Uri

class MainActivity : AppCompatActivity() {
    companion object {
        // The Go server lives for the process, even when Android recreates the activity.
        private var serverPort: Int? = null
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        Log.i("{{{ .Key }}}", "{{{ .Name }}} is starting")
        val path = getFilesDir().getAbsolutePath()
        val port = serverPort ?: cmd.Cmd.lib(path).also { serverPort = it }
        Log.i("{{{ .Key }}}", "{{{ .Name }}} has started with path [${path}] on port [${port}]")
        setContentView(R.layout.activity_main)

        val webView: WebView = findViewById(R.id.webview)
        val client = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, url: String): Boolean {
                return if (url.startsWith("http://localhost")) {
                    false
                } else {
                    view.context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
                    true
                }
            }
        }
        webView.setWebViewClient(client)
        val settings = webView.getSettings();

        settings.loadsImagesAutomatically = true;
        settings.javaScriptEnabled = true;
        settings.domStorageEnabled = true;

        // $PF_SECTION_START(webview)$
        // $PF_SECTION_END(webview)$
        webView.loadUrl("http://localhost:${port}/")
    }
}
