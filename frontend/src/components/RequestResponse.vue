<script lang="ts">
import {defineComponent, ref} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import EnvChooser from "@/components/EnvChooser.vue";
import Inputter from "@/components/Inputter.vue";
import {useNotification} from "naive-ui";
import MonacoEditor from "@/components/MonacoEditor.vue";
import UrlInputter from "@/components/UrlInputter.vue";
import {Copy, CopyOutline} from '@vicons/ionicons5'
import {BookStar24Filled,Checkmark12Filled} from "@vicons/fluent";
import {useDebounceFn} from "@vueuse/core";
import {models} from "../../wailsjs/go/models";


export default defineComponent({
  components: {BookStar24Filled, UrlInputter, MonacoEditor, Inputter, EnvChooser, Copy, CopyOutline,Checkmark12Filled},
  name: 'RequestResponse',
  setup() {
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const {theme, changeTheme} = useConfig()
    const resizerSelected = ref(false)
    const inputQuery = ref('')
    const notification = useNotification()
    const isCopyIconHovered = ref(false)
    const isCopyIconClicked = ref(false)

    favStore.$onAction(({name, after}) => {
      if (name === "setSelectedNodeInfo" || name === "setSelectedEnv") {
        after(() => {
          console.log("fav store setSelected updated:");
          favStore.updateUrlQuery(notification)
        });
      }
    });

    return {
      theme,
      changeTheme,
      favStore,
      resizerSelected,
      inputQuery,
      responseStore,
      notification,
      isCopyIconHovered,
      isCopyIconClicked,
      Copy,
      CopyOutline,
      Checkmark12Filled,
    }
  },
  computed: {
    disabled() {
      console.log('disabled count ', this.favStore.getSelectedEnv != null && this.favStore.selectedNodeInfo.methodName != '')
      return this.favStore.getSelectedEnv == null || this.favStore.selectedNodeInfo.methodName == ''
    }
  },
  methods: {
    handleClick() {
      const url = this.favStore.getUrl
      if (url) {
        this.responseStore.fetchResponse(url, this.favStore.selectedNodeInfo.jsonSchema,
            this.favStore.selectedNodeInfo.headers as models.Header[], this.notification)
      }
    },
    generateCurl() {
      if (this.favStore.selectedEnv) {
        this.isCopyIconClicked = true

        this.favStore.generateCurl(this.favStore.selectedEnv.key, this.notification)

        useDebounceFn(() => {
          this.isCopyIconClicked = false
        }, 2000)()
      }
    }
  },
})
</script>

<template>
  <n-flex justify="space-between"
          :wrap="false"
          align="center">
    <div>
      <EnvChooser></EnvChooser>
    </div>
    <UrlInputter/>
    <n-button class="button"
              round
              size="large"
              @click="handleClick">
      Send
    </n-button>
  </n-flex>
  <n-split class="resize-group"
           :min="0.25"
           :max="0.75">
    <template #1>
      <div class="header">
        <n-flex justify="start"
                :wrap="false"
                align="center"
                :size="1">
          <div class="text-wrap">
            <div class="text">
              <router-link to="/postman/headers">
                Headers
              </router-link>
            </div>
          </div>
          <div class="text-wrap">
            <n-flex justify="start"
                    :wrap="false"
                    align="center"
                    :size="1">
              <div class="bodyText">
                <router-link to="/postman/body">
                  Body
                </router-link>
              </div>
              <div class="bodyState"
                   :class="favStore.isValidationSchemeErr ? 'bodyStateErr' : ''"></div>
            </n-flex>
          </div>
        </n-flex>
      </div>
      <div class="divider"/>
      <div>
        <router-view></router-view>
      </div>
    </template>
    <template #2>
      <div class="header">
        <n-flex justify="space-between"
                :wrap="false"
                align="center"
                :size="1">
          <div class="text-wrap response">
            <n-flex justify="start"
                    :wrap="false"
                    align="center"
                    :size="1">
              <div class="bodyText">
                Response
              </div>
              <div class="statusCode"
                   :class="responseStore.getStatusCode != 200 ? 'statusCodeNot200' : ''">
                {{ responseStore.getStatusCode }}
              </div>
              <div class="responseTime">
                {{ responseStore.getResponseTime }}ms
              </div>
            </n-flex>
          </div>
          <div class="text-wrap"
               :class="disabled ? 'disabled' : ''"
               @click="generateCurl"
               @mouseover="disabled ? '' : isCopyIconHovered = true"
               @mouseleave="disabled ? '' : isCopyIconHovered = false">
            <n-flex justify="start"
                    :wrap="false"
                    align="center"
                    :size="1">
              <div class="bodyText">
                cURL
              </div>
              <n-icon class="curl-icon smooth-icon"
                      :component="isCopyIconClicked ? Checkmark12Filled : isCopyIconHovered ? Copy : CopyOutline"
                      color="#73DC8C"
              />
            </n-flex>
          </div>
        </n-flex>
      </div>
      <div class="divider"/>
      <MonacoEditor :isRequestEditor="false"></MonacoEditor>
    </template>
  </n-split>
</template>

<style>
.resize-group {
  background-color: #231F1F;
  border-radius: 15px;
  height: 90vh;
}

.text-wrap {
  user-select: none;
  cursor: pointer;
  border-radius: 10px;
}

.text-wrap.response{
  cursor: default;
}

.text-wrap:hover {
  background-color: #323030;
}

.text {
  margin: 5px 10px;
}

.bodyText {
  margin: 5px 5px 5px 10px;
}

.statusCode {
  color: #73DC8C;
  margin: 5px 5px 5px 10px;
  user-select: none;
}

.statusCode.statusCodeNot200 {
  color: #FFA24E;
}

.responseTime {
  color: #999794;
  margin-right: 10px;
}

.header {
  padding: 10px;
}

.divider {
  height: 1px;
  background-color: #2D2929;
}

.bodyState {
  width: 7px;
  height: 7px;
  background-color: #73DC8C;
  border-radius: 50%;
  margin-right: 10px;
}

.bodyState.bodyStateErr {
  background-color: #FFA24E;
}

.curl-icon {
  margin-right: 10px;
}

.text-wrap:hover .curl-icon {
  transform: scale(1.3); /* Slight zoom effect */
  opacity: 0.8; /* Optional fade effect */
  transition: transform 1s ease, opacity 0.3s ease;
}

.text-wrap:active .curl-icon {
  transform: scale(0.7); /* Slight shrink effect on click */
  transition: transform 1s ease;
}

.text-wrap.disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

</style>