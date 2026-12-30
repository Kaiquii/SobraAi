#!/bin/sh
set -eu

mode=${1:---build}
case "$mode" in
    --typecheck|--build|--test-data) ;;
    *) printf '%s\n' 'Uso: /bin/sh iosApp/check-widgets.sh [--typecheck|--build|--test-data]' >&2; exit 2 ;;
esac

if [ "$(uname -s)" != Darwin ]; then
    printf '%s\n' 'Esta verificação exige macOS e Xcode. Nenhuma validação Apple foi executada.' >&2
    exit 1
fi

ios_root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mobile_root=$(CDPATH= cd -- "$ios_root/.." && pwd)
if [ "$mode" = --test-data ]; then
    test_binary=$(mktemp /tmp/sobraai-widget-data.XXXXXX)
    trap 'rm -f "$test_binary"' EXIT HUP INT TERM
    xcrun --sdk macosx swiftc -swift-version 5 -parse-as-library \
        "$ios_root/Widgets/FinanceWidgetData.swift" "$ios_root/Tests/WidgetDataTests.swift" -o "$test_binary"
    "$test_binary" "$ios_root/Tests/widget-snapshot.json"
    exit 0
fi

sdk_path=$(xcrun --sdk iphonesimulator --show-sdk-path)

xcrun --sdk iphonesimulator swiftc -swift-version 5 -parse-as-library -typecheck \
    -target arm64-apple-ios15.0-simulator -sdk "$sdk_path" \
    "$ios_root/Widgets/FinanceWidgetData.swift" \
    "$ios_root/Widgets/FinanceWidgets.swift" \
    "$ios_root/SobraAi/FinanceWidgetBridge.swift"

printf '%s\n' 'Verificação de tipos Swift dos widgets concluída. Build/link do aplicativo e assinatura ainda não foram verificados.'
if [ "$mode" = --typecheck ]; then exit 0; fi

if [ "$(uname -m)" != arm64 ]; then
    printf '%s\n' 'O build do simulador deste projeto exige Mac Apple Silicon com Terminal/JDK ARM64.' >&2
    exit 1
fi
if [ ! -f "$ios_root/Configuration/Local.xcconfig" ]; then
    printf '%s\n' 'Crie iosApp/Configuration/Local.xcconfig conforme o guia de teste dos widgets e configure a API HTTPS.' >&2
    exit 1
fi

derived_data="$mobile_root/.artifacts/widgets-ios/DerivedData"
xcodebuild -project "$ios_root/SobraAi.xcodeproj" -scheme SobraAi \
    -configuration Debug -sdk iphonesimulator \
    -destination 'generic/platform=iOS Simulator' \
    -derivedDataPath "$derived_data" CODE_SIGNING_ALLOWED=NO ARCHS=arm64 ONLY_ACTIVE_ARCH=YES build

app_path="$derived_data/Build/Products/Debug-iphonesimulator/SobraAi.app"
extension_path="$app_path/PlugIns/SobraAiWidgets.appex"
if [ ! -d "$extension_path" ]; then
    printf '%s\n' 'O build não incorporou SobraAiWidgets.appex ao aplicativo.' >&2
    exit 1
fi

app_group=$(/usr/libexec/PlistBuddy -c 'Print :WidgetAppGroup' "$app_path/Info.plist")
extension_group=$(/usr/libexec/PlistBuddy -c 'Print :WidgetAppGroup' "$extension_path/Info.plist")
app_id=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$app_path/Info.plist")
extension_id=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$extension_path/Info.plist")
extension_type=$(/usr/libexec/PlistBuddy -c 'Print :NSExtension:NSExtensionPointIdentifier' "$extension_path/Info.plist")

if [ -z "$app_group" ] || [ "$app_group" != "$extension_group" ]; then
    printf '%s\n' 'App Group divergente entre aplicativo e extensão. Confira WIDGET_APP_GROUP nos dois targets.' >&2
    exit 1
fi
if [ "$extension_id" != "$app_id.widgets" ] || [ "$extension_type" != com.apple.widgetkit-extension ]; then
    printf '%s\n' 'O identificador ou o tipo da extensão não corresponde ao aplicativo.' >&2
    exit 1
fi

printf '%s\n' 'Build Debug para simulador e incorporação dos widgets conferidos. Nenhum simulador foi iniciado.'
printf '%s\n' 'Para testar no iPhone: configure a equipe/App Groups dos dois targets, selecione seu aparelho no Xcode e use Run.'
printf '%s\n' 'Provisionamento, assinatura e funcionamento em aparelho ainda precisam ser confirmados.'
