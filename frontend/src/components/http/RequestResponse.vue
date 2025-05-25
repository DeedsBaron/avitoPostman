<script lang="ts">
import {computed, defineComponent, ref, onMounted, onUnmounted} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import EnvChooser from "@/components/http/EnvChooser.vue";
import Inputter from "@/components/http/Inputter.vue";
import {useNotification} from "naive-ui";
import MonacoEditor from "@/components/http/MonacoEditor.vue";
import UrlInputter from "@/components/http/UrlInputter.vue";
import {Copy, CopyOutline} from '@vicons/ionicons5'
import {BookStar24Filled,Checkmark12Filled} from "@vicons/fluent";
import {useDebounceFn} from "@vueuse/core";
import {models} from "../../../wailsjs/go/models";
import {unsubscribe} from "node:diagnostics_channel";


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
    const isLoading = ref(false)
    const time = ref('')

    const unsub = favStore.$onAction(({name, after}) => {
      if (name === "setSelectedEnv") {
        after(() => {
          favStore.updateUrlQuery(notification)
        });
      }
    });

    const disabled = computed(() => {
      console.log('disabled count:', favStore.getSelectedEnv != null && favStore.selectedNodeInfo.methodName != '');
      return favStore.getSelectedEnv == null || favStore.selectedNodeInfo.methodName == '';
    });

    const handleKeydown = (e: KeyboardEvent) => {
      if (!disabled.value && ((e.metaKey || e.ctrlKey) && e.key === "Enter")){
        console.log('req response handle key', e, disabled)
        handleClick()
      }
    };

    const handleClick = () => {
      isLoading.value = true
      console.log(isLoading.value)
      const url = favStore.getUrl
      if (url) {
        responseStore.fetchResponse(url, favStore.selectedNodeInfo, notification).then(() => {
          console.log(isLoading.value)
            favStore.fetchHistory(notification)
            isLoading.value = false
            time.value = new Date().toLocaleTimeString()
        });
      }
    }

    onMounted(() => {
      document.addEventListener("keydown", handleKeydown);
    });

    onUnmounted(() => {
      document.removeEventListener("keydown", handleKeydown);
      unsub()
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
      disabled,
      handleClick,
      handleKeydown,
      isLoading,
      time,
    }
  },
  methods: {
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
              :disabled="disabled"
              :class="disabled ? 'disabled' : ''"
              round
              size="large"
              :loading=isLoading
              @click="handleClick">
      Send
    </n-button>
  </n-flex>
  <n-split class="resize-group"
           :min="0.25"
           :max="0.75"
  >
    <template #1>
      <div class="header">
        <n-flex justify="start"
                :wrap="false"
                align="center"
                :size="1">
          <div class="text-wrap">
            <div class="text">
              <router-link to="/main/postman/headers">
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
                <router-link to="/main/postman/body">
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
              <div class="responseTime">
                {{ time }}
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
              <n-icon class="curl-icon"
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
  height: 100vh;
  background-color: #231F1F;
  border-top-left-radius: 15px;
  border-top-right-radius: 15px;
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

.button.disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

</style>