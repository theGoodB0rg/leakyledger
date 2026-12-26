# LeakyLedger is a security lab: keep the code readable for anyone who opens the
# APK in jadx. R8 still shrinks and optimises; it just does not rename.
-dontobfuscate

# The chat WebView calls into this bridge by name (a deliberate vulnerability).
-keepclassmembers class * {
    @android.webkit.JavascriptInterface <methods>;
}
