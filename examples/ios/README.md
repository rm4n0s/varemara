# Setting inspector for iPhone

Edit a setting in SwiftUI and see the value or the route of an error. The screen calls all three functions in [applib](../applib) through its generated C header. Each word comes back through a callback. Swift copies the word while the library still owns it.

## Simulator

On an Apple silicon Mac, select Xcode with an installed iPhone simulator. Use Go and the [portable command-line tools](../../scripts/README.md). From the repository root run

```sh
examples/ios/build.sh
```

The script uses the first available iPhone, boots it if needed and builds an unsigned simulator app in a temporary project. It installs a separate test copy, runs it with `simctl launch --console-pty` and compares its `screen:` lines with [want.txt](want.txt). The test shows `width = 80` followed by `width = wide`, then exits. The script removes its copy of the app and shuts down a simulator it started.

## Interactive use and a physical phone

Create a local copy of the framework next to the Xcode project.

```sh
cd examples/ios
../../scripts/xcframework.sh ../applib applib
open Varemara.xcodeproj
```

For an interactive session, choose an iPhone simulator in Xcode and click Run. Tap **Try invalid input** to see how the error reaches Swift. To rebuild the framework, move the previous generated `applib.xcframework` out of this directory first.

For a physical iPhone, select the Varemara target and open **Signing & Capabilities**. Choose your own team and a unique bundle identifier. Select your connected phone and run from Xcode, which signs the app. No signing identity or provisioning profile is stored here or requested by the script. Keep personal signing changes local.
