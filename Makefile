BUILD_BIN_DIR=build/bin
BUILD_DIR=build
APP_NAME=AvitoPostman.app
DMG_NAME=AvitoPostman.dmg

dev:
	wails dev

build:
	wails build --clean
	codesign -fs "Ryndya Egor Igorevich" ${BUILD_BIN_DIR}/${APP_NAME}
	create-dmg \
      --volname "AvitoPostman Installer" \
      --window-pos 200 120 \
      --window-size 640 591 \
      --icon-size 100 \
      --icon ${APP_NAME} 212 150 \
      --hide-extension ${APP_NAME} \
      --app-drop-link 428 150 \
      --background ${BUILD_DIR}/dmg_background.png \
      ${BUILD_BIN_DIR}/${DMG_NAME} \
      ${BUILD_BIN_DIR}/${APP_NAME}

.PHONY: dev build