BUILD_BIN_DIR=build/bin
BUILD_DIR=build
APP_NAME=cURLito.app
ARM_DMG_NAME=cURLito_arm64.dmg
AMD_DMG_NAME=cURLito_amd64.dmg
INSTALLERS_DIR = ${BUILD_DIR}/Installers/
WAILS?=$(HOME)/go/bin/wails

dependencies:
	@# TODO: Think about version upgrade
	@[ -f $(WAILS) ] || go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.1
.PHONY: dependencies

dev: dependencies
	$(WAILS) dev
.PHONY: dev

build:
	$(WAILS) build --clean
	# codesign -fs "Ryndya Egor Igorevich" ${BUILD_BIN_DIR}/${APP_NAME}
	./scripts/create-dmg \
	  --skip-jenkins \
      --volname "cURLito Installer" \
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
.PHONY: build

amd64_build:
	$(WAILS) build --clean --platform darwin/amd64
	codesign -fs "Ryndya Egor Igorevich" ${BUILD_BIN_DIR}/${APP_NAME}
	./scripts/create-dmg \
	  --skip-jenkins \
	  --volname "cURLito Installer" \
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
.PHONY: amd64_build

prod_builds: amd64_build build
.PHONY: prod_builds

image:
	docker build --build-arg SSH_KEY="$$(cat ~/.ssh/id_rsa)" \
	--build-arg SSH_PUB_KEY="$$(cat ~/.ssh/id_rsa.pub)" \
	--build-arg KNOWN_HOSTS="$$(cat ~/.ssh/known_hosts)" \
	-f ./build/linux/Dockerfile -t myimage .
.PHONY: image

run:
	docker run myimage
.PHONY: run

release: dependencies prod_builds
	mkdir .artifacts
	mv $(INSTALLERS_DIR)/* .artifacts/
.PHONY: release
