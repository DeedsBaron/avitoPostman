BUILD_BIN_DIR=build/bin
BUILD_DIR=build
APP_NAME=AvitoPostman.app
ARM_DMG_NAME=AvitoPostman_arm64.dmg
AMD_DMG_NAME=AvitoPostman_amd64.dmg
INSTALLERS_DIR = ${BUILD_DIR}/Installers/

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
      ${BUILD_BIN_DIR}/${ARM_DMG_NAME} \
      ${BUILD_BIN_DIR}/${APP_NAME}
	mv -f ${BUILD_BIN_DIR}/${ARM_DMG_NAME} ${INSTALLERS_DIR}

amd64_build:
	wails build --clean --platform darwin/amd64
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
	  ${BUILD_BIN_DIR}/${AMD_DMG_NAME} \
	  ${BUILD_BIN_DIR}/${APP_NAME}
	mv -f ${BUILD_BIN_DIR}/${AMD_DMG_NAME} ${INSTALLERS_DIR}

prod_builds: amd64_build build

image:
	docker build --build-arg SSH_KEY="$$(cat ~/.ssh/id_rsa)" \
	--build-arg SSH_PUB_KEY="$$(cat ~/.ssh/id_rsa.pub)" \
	--build-arg KNOWN_HOSTS="$$(cat ~/.ssh/known_hosts)" \
	-f ./build/linux/Dockerfile -t myimage .

run:
	docker run myimage


.PHONY: dev build