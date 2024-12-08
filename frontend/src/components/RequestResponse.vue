<script lang="ts">
import {defineComponent, ref} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import EnvChooser from "@/components/EnvChooser.vue";
import Inputter from "@/components/Inputter.vue";
import {useEnvStore} from "@/store/env";
import {useNotification} from "naive-ui";
import MonacoEditor from "@/components/MonacoEditor.vue";
import Text from "@/components/Text.vue";

export default defineComponent({
  components: {Text, MonacoEditor, Inputter, EnvChooser},
  name: 'RequestResponse',
  setup() {
    const envStore = useEnvStore()
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const {theme, changeTheme} = useConfig()
    const resizerSelected = ref(false)
    const inputQuery = ref('')
    const urlQuery = ref('')
    const notification = useNotification()


    function updateUrlQuery() {
      if (envStore.getSelectedEnv) {
        let selectedService = favStore.selectedService ? favStore.selectedService + '/' : ''
        let selectedMethodName = favStore.selectedMethodName ? favStore.selectedMethodName + '/' : ''
        urlQuery.value = envStore.getSelectedEnv.url +
            "service-" +
            selectedService +
            selectedMethodName
      }
    }

    envStore.$subscribe(() => {
      updateUrlQuery()
    })

    favStore.$subscribe(() => {
      updateUrlQuery()
    })

    return {
      theme,
      changeTheme,
      favStore,
      resizerSelected,
      envStore,
      urlQuery,
      inputQuery,
      responseStore,
      notification,
    }
  },
  methods: {
    handleClick() {
      this.responseStore.fetchResponse(this.urlQuery, this.favStore.selectedJsonSchema, this.notification)
    }
  },
})
</script>

<template>
  <n-flex
      justify="space-between"
      :wrap="false"
      align="center"
  >
    <div>
      <EnvChooser>
      </EnvChooser>
    </div>
      <Text v-model="urlQuery" />
    <n-button class="button"
              round size="large"
              @click="handleClick"
    >
      Send
    </n-button>
  </n-flex>
  <n-split class="resize-group">
    <template #1>
      <div class="header">
        <n-flex
                justify="start"
                :wrap="false"
                align="center"
                :size="1"
        >
          <div class="text-wrap">
              <div class="text">
                <router-link to="/postman/headers">
                Headers
                </router-link>
              </div>
            </div>
          <div class="text-wrap">
            <n-flex
                justify="start"
                :wrap="false"
                align="center"
                :size="1"
            >
              <div class="bodyText">
                <router-link to="/postman/body">
                  Body
                </router-link>
              </div>
              <div class="bodyState"
                   :class="favStore.isValidationSchemeErr ? 'bodyStateErr' : ''"
              ></div>
            </n-flex>
          </div>
        </n-flex>
      </div>
      <router-view></router-view>
      <div class ="divider" />
    </template>
    <template #2>
      <div class="header">
        <n-flex
            justify="start"
            :wrap="false"
            align="center"
            :size="1"
        >
          <div class="text-wrap">
            <n-flex
                justify="start"
                :wrap="false"
                align="center"
                :size="1"
            >
              <div class="bodyText">
                  Response
              </div>
              <div class="statusCode"
                   :class="responseStore.getStatusCode != 200 ? 'statusCodeNot200' : ''"
              >
                {{responseStore.getStatusCode}}
              </div>
              <div class="responseTime"
              >
                {{responseStore.getResponseTime}}ms
              </div>
            </n-flex>
          </div>
        </n-flex>
      </div>
      <div class ="divider" />
      <MonacoEditor
          :is-request-editor="false"
      ></MonacoEditor>
    </template>
  </n-split>
</template>

<style>
.resize-group {
  background-color: #231F1F;
  border-radius: 15px;
  height: 100vh;
}

.text-wrap {
  border-radius: 10px;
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
  color:#FFA24E;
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

</style>