# iOS

The **`ios`** module enables your application to build native iOS applications using a system WebView-based approach.
It provides the necessary templates, build scripts, and configuration to package your web application as a native iOS app.

## Overview

This module provides:

- **Native iOS App Template**: Complete Xcode project template with WebView integration
- **Build Automation**: Scripts to build and package iOS applications from your web app
- **Asset Management**: Icon and launch screen configuration through your application's configuration
- **WebView Bridge**: Seamless integration between your web application and iOS runtime

## Key Features

### WebView-Based Architecture
- Leverages native iOS WebView (WKWebView) for optimal performance
- Full access to your web application's functionality
- Native iOS chrome with web content

### Build Integration
- Automated build process via `./bin/build/ios.sh` script
- Integrates with the normal application build system
- Generates ready-to-submit Xcode projects

### Asset Configuration
- Configure app icons through the Project Forge UI or CLI
- Customize launch screens and app metadata
- Automatic asset generation for multiple iOS device sizes

### Development Workflow
- Test locally with iOS Simulator
- Debug with Safari Web Inspector
- Hot reload during development

## Requirements

### Build Prerequisites
- **macOS**: Required for iOS development and Xcode
- **Xcode**: Latest version with iOS SDK
- **iOS Build Option**: Must be enabled in your application's configuration

### Target Compatibility
- **iOS 15.0+**: Minimum supported iOS version
- **iPhone and iPad**: Universal app support
- **All device orientations**: Responsive design support

## Usage

### 1. Enable iOS Builds

In the Project Forge UI, enable "iOS" in build options, or add the "iOS" build option in your application's configuration file

### 2. Configure App Settings

Set up your iOS app metadata through your application's configuration or the Project Forge UI:
- App name and bundle identifier
- One opaque 1024 × 1024 app icon. Xcode generates the smaller sizes.
- Launch screen configuration
- App Store metadata

#### Home Screen icon

Install librsvg for `rsvg-convert`. In **Edit → Metadata**, choose a library icon or set
**App icon source** to a project-relative SVG. Enable **Keep original icon colors**
for multicolor artwork. Save, then choose **SVG → iOS only** or run
`projectforge svg mode=refresh target=ios` from the project root.

Forge writes `1024.png` and `Contents.json` in
`tools/ios/app/Assets.xcassets/AppIcon.appiconset/`. The iOS settings under
`info` affect only that icon.

| Setting | Effect |
| --- | --- |
| `iosIconBackground` | Opaque `#RRGGBB` background, white by default. |
| `iosIconPadding` | Inset in pixels on each side, 0 through 511. The default is 0. |
| `iosIconFill` | Optional `#RRGGBB` default fill in place of the theme color. Explicit SVG colors take precedence. Keeping original colors skips this fill. |

### 3. Build the iOS App

Run `./bin/build/ios.sh [version]` to build the Go framework, generate the Xcode project and sign the app for development.
The version defaults to `0.0.0`. The script writes both ZIP files to `build/dist/`.

If Xcode rejects your login or cannot find a provisioning profile, sign in again under **Xcode → Settings → Apple Accounts**.
Check that the account has access to the development team and bundle ID in `tools/ios/xcodegen.yml`, then rerun the script.
Xcode handles [automatic provisioning](https://developer.apple.com/documentation/xcode/running-your-app-on-simulated-or-physical-devices).

To check compilation and linking without an Apple account, run `./bin/build/ios.sh --unsigned [version]`.
The resulting `_ios_app_unsigned.zip` is separate from the signed app archive. The app requires signing before installation on a device.

### 4. Development and Testing

```bash
# Open generated Xcode project
open ./build/dist/mobile_ios_app_arm64/YourApp.xcodeproj

# Or build from command line
cd ./build/dist/mobile_ios_app_arm64
xcodebuild -scheme YourApp -destination 'platform=iOS Simulator,name=iPhone 14'
```

## Project Structure

### Generated Files

The generated Xcode project lives in `build/dist/mobile_ios_app_arm64/`.
It references the Swift files and asset catalog in `tools/ios/app/`.

### Template Source

The iOS template is located at:

```
./tools/ios/
├── xcodegen.yml               # Xcode project definition
├── app.entitlements
└── app/                       # Swift sources and Assets.xcassets
```

## Configuration

### App Settings

Configure your iOS settings:

- **Bundle Identifier**: Unique app identifier (e.g., `com.yourcompany.yourapp`)
- **Display Name**: App name shown on iOS home screen

### WebView Configuration

The module automatically configures:
- **Local Server**: Starts your server on an available port
- **Network Access**: Allows external network requests
- **JavaScript**: Enabled with full API access
- **Storage**: Persistent local storage support

## Development Tips

### Testing
- Use iOS Simulator for rapid testing
- Test on physical devices for performance validation
- Verify network connectivity and offline behavior

### Debugging
- Enable Safari Web Inspector for debugging web content
- Use Xcode debugger for native iOS issues
- Monitor WebView console logs

## Limitations

### Build Dependencies
- Requires macOS for building and testing
- Xcode installation and setup required
- Apple Developer account needed for App Store distribution

## Troubleshooting

### Common Issues

**Build fails with Xcode errors:**
```bash
# Ensure Xcode command line tools are installed
sudo xcode-select --install

# Verify iOS build option is enabled in your application's configuration
```

**App crashes on launch:**
- Check that your web server is accessible from iOS app
- Verify network permissions in Info.plist
- Review WebView console logs

**Icons not showing:**
- Check the current PNG preview on the SVG page and refresh with **iOS only**.
- Confirm the catalog is under `tools/ios/app/`. Older versions wrote PNGs one directory higher.
- Rebuild the iOS app after refreshing the icon.

## Source Code

- **Repository**: https://github.com/kyleu/projectforge/tree/main/module/ios
- **License**: [CC0](https://creativecommons.org/publicdomain/zero/1.0) (Public Domain)
- **Author**: Kyle U (kyle@kyleu.com)

## See Also

- [Project Forge Documentation](https://projectforge.dev) - Complete documentation
