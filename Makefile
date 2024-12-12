BUILD_DIR=build/bin
APP_NAME=AvitoPostman.app
DMG_NAME=AvitoPostman.dmg

dev:
	wails dev

build:
	wails build --clean
	codesign -fs "Ryndya Egor Igorevich" ${BUILD_DIR}/${APP_NAME}
	create-dmg \
      --volname "AvitoPostman Installer" \
      --window-pos 200 120 \
      --window-size 600 400 \
      --icon-size 100 \
      --icon ${APP_NAME} 150 150 \
      --hide-extension ${APP_NAME} \
      --app-drop-link 450 150 \
      ${BUILD_DIR}/${DMG_NAME} \
      ${BUILD_DIR}/${APP_NAME}

.PHONY: dev build