# {{{ .Name }}} Android Project

Run `./bin/build/android.sh` from the repository root with gomobile, gobind, Gradle 7, JDK 11, the Android SDK (platform 30, build tools 30.0.2) and the NDK installed. Set `ANDROID_HOME` to the SDK directory. The script uses `JAVA_HOME` when it points to JDK 11 and otherwise looks for JDK 11 on macOS or checks the compiler on PATH on Linux.

Edit the template here. The build copies it to `build/dist/mobile_android_app_arm64`. To regenerate the launcher icons from the project artwork, run `projectforge svg mode=refresh target=android`.
