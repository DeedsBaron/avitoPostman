<script lang="ts">
import {defineComponent, ref} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useDatabusStore} from "@/store/databus";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import {useResponseStore} from "@/store/response";
import EnvChooser from "@/components/http/EnvChooser.vue";
import Inputter from "@/components/http/Inputter.vue";
import {useNotification} from "naive-ui";
import MonacoEditor from "@/components/http/MonacoEditor.vue";
import UrlInputter from "@/components/http/UrlInputter.vue";
import {Copy, CopyOutline} from '@vicons/ionicons5'
import {BookStar24Filled,Checkmark12Filled} from "@vicons/fluent";
import {QuestionCircle20Regular, QuestionCircle20Filled} from '@vicons/fluent'
import {TopicRound} from "@vicons/material";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";
import {BUS_TYPE_DATABUS} from "@/constant/constant";
import { useRoute, useRouter } from 'vue-router'


export default defineComponent({
  components: {
    MonacoEditorTooltip, TopicRound,
    BookStar24Filled,
    UrlInputter,
    MonacoEditor,
    Inputter,
    EnvChooser,
    Copy,
    CopyOutline,
    Checkmark12Filled,
    QuestionCircle20Regular,
    QuestionCircle20Filled
  },
  name: 'ProduceConsume',
  setup() {
    const favStore = useFavouriteServiceStore()
    const favDatabusStore = useFavouriteDatabusStore()
    const databusStore = useDatabusStore()
    const responseStore = useResponseStore()
    const {theme, changeTheme} = useConfig()
    const notification = useNotification()
    const isInfoIconClicked = ref(false)
    const route = useRoute()
    const router = useRouter()
    const isCopied = ref(false)
    const isCopyIconHovered = ref(false)
    const isProducingLoading = ref(false)


    return {
      theme,
      changeTheme,
      favStore,
      responseStore,
      notification,
      isInfoIconClicked,
      databusStore,
      favDatabusStore,
      Copy,
      CopyOutline,
      Checkmark12Filled,
      QuestionCircle20Regular,
      QuestionCircle20Filled,
      route,
      router,
      isCopied,
      isCopyIconHovered,
      isProducingLoading
    }
  },
  unmounted() {
    document.removeEventListener('keydown', () => {
      this.isInfoIconClicked = false
    })
  },
  mounted() {
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        this.isInfoIconClicked = false
      }
    })
    if (this.favDatabusStore.lastRouterNode === 'consume' ||
        this.favDatabusStore.lastRouterNode === 'produce') {
      this.router.push('/main/data-bus/' + this.favDatabusStore.lastRouterNode)
    }
  },
  methods: {
    handleInfo() {
      if (!this.disabled) {
        this.isInfoIconClicked = !this.isInfoIconClicked
      }
    },
    async produceMessages() {
      this.isProducingLoading = true
      await this.favDatabusStore.produceBusMessage(BUS_TYPE_DATABUS, this.notification)
      this.isProducingLoading = false

    },
    async copyTopicName() {
      try {
        await navigator.clipboard.writeText(this.favDatabusStore.selectedNodeInfo.topicName)
        this.isCopied = true

        setTimeout(() => {
          this.isCopied = false
        }, 1500)
      } catch (err) {
        this.notification.error({
          content: 'Failed to copy topic name',
        })
        console.error('copy failed', err)
      }
    },
    setLastDatabusChild(which: 'produce' | 'consume') {
      if (!this.disabled) {
        this.favDatabusStore.lastRouterNode = which
        this.router.push('/main/data-bus/' + which)
      }
    },
  },
  computed: {
    maxRows() {
      return Math.max(this.favDatabusStore.getProducers?.length, this.favDatabusStore.getConsumers?.length)
    },
    disabled() {
      return this.favDatabusStore.selectedNodeInfo.topicName == ''
    },
  }
})
</script>

<template>
  <div class="databus-header">
    <n-flex justify="space-between" :wrap="false">
      <n-flex justify="start"
              :wrap="false"
              align="center"
              :size="5">
        <div class="databus-env-chooser-wrap">
          ENv
          <!--            <EnvChooser></EnvChooser>-->
        </div>

        <div class="bus-text-wrap"
             @click="setLastDatabusChild('produce')"
             :class="{ 'disabled': disabled, 'selected': route.name == 'produce' }"
        >
          <n-flex justify="start"
                  :wrap="false"
                  align="center"
                  :size="1">
            <div class="text"
                 :class="{ 'disabled': disabled}"
            >
              <span style="color: #4B78E6">Produce</span>
            </div>
          </n-flex>
        </div>

        <div class="bus-text-wrap"
             @click="setLastDatabusChild('consume')"
             :class="{ 'disabled': disabled, 'selected': route.name == 'consume' }"
        >
          <n-flex justify="start"
                  :wrap="false"
                  align="center"
                  :size="1">
            <div class="text"
                 :class="{ 'disabled': disabled}"
            >
              <span style="color: #8CB4CD">Consume</span>
            </div>
          </n-flex>
        </div>

        <div v-if="!disabled && favDatabusStore.lastRouterNode != ''"
            class="text-wrap"
             :class="disabled ? 'disabled' : ''"
             @click="copyTopicName"
             @mouseover="disabled ? '' : isCopyIconHovered = true"
             @mouseleave="disabled ? '' : isCopyIconHovered = false">
          <n-flex justify="start"
                  :wrap="false"
                  align="center"
                  :size="1">
            <div class="bodyText">
              <span class="ellipsis"
                  style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName}}</span>
            </div>
            <n-icon class="curl-icon"
                    :component="isCopied ? Checkmark12Filled : isCopyIconHovered ? Copy : CopyOutline"
                    color="#DCDE52"
            />
          </n-flex>
        </div>
      </n-flex>
      <n-flex align="center" :wrap="false">
        <div class="text-wrap"
             @click="handleInfo"
             :class="disabled ? 'disabled' : ''"
        >
          <n-flex justify="start"
                  :wrap="false"
                  align="center"
                  :size="1">
            <div class="bodyText">
              INFO
            </div>
            <n-icon class="curl-icon"
                    size="20"
                    :component="isInfoIconClicked? QuestionCircle20Filled : QuestionCircle20Regular"
                    color="#73DC8C"
            />
          </n-flex>
        </div>
        <n-button v-if ="route.name == 'produce'"
                  class="button"
                  :disabled="disabled"
                  :class="disabled ? 'disabled' : ''"
                  round
                  size="large"
                  :loading=isProducingLoading
                  @click="produceMessages">
          Produce
        </n-button>
        <n-button v-else-if ="route.name == 'consume'"
                  class="button"
                  :disabled="disabled"
                  :class="disabled ? 'disabled' : ''"
                  round
                  size="large"
                  :loading=isProducingLoading
                  @click="()=>{}">
          Consume
        </n-button>
        <div v-else >
        </div>
      </n-flex>
    </n-flex>
  </div>
  <div class="divider"/>
  <div v-if="route.name == 'databus' && !isInfoIconClicked"
       class="databus-title">
    <n-split v-if="isInfoIconClicked"
             class="databus-resize-group"
             :min="0.25"
             :max="0.75"
    >
      <template #1>
        <div>
          Please select a topic and consume/produce action
        </div>
      </template>
      <template #2>
        <div class=bus-info-wrap>
          <n-scrollbar style="max-height: 96vh;">
            <n-thing>
              <template #avatar>
                <n-avatar>
                  <n-icon color="#4B78E6">
                    <TopicRound/>
                  </n-icon>
                </n-avatar>
              </template>
              <template #header>
                <span style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName }}</span>
              </template>
              <template #description>
                {{ favDatabusStore.selectedNodeInfo?.description ?? '' }}
              </template>
              <MonacoEditorTooltip
                  :can-edit="false"
                  monaco-id="monaco-info"
                  color="#231F1F"
                  :editor-value="favDatabusStore.selectedNodeInfo.jsonSchema"
              >
              </MonacoEditorTooltip>
              <template #footer>
                <div><span style="color: #FFA24E">Owner:</span> {{ favDatabusStore.selectedNodeInfo.owner }} <br></div>
                <n-table class="table" :bordered="true" :single-line="false" size="small">
                  <thead>
                  <tr>
                    <th v-if="favDatabusStore.getProducers" style="text-align: center"><span style="color: #8CB4CD">Producers</span></th>
                    <th v-if="favDatabusStore.getConsumers" style="text-align: center"><span style="color: #8CB4CD">Consumers</span></th>
                  </tr>
                  </thead>
                  <tbody>
                  <tr v-for="rowIndex in maxRows" :key="rowIndex">
                    <td v-if="favDatabusStore.getProducers?.length">
                      {{ favDatabusStore.getProducers[rowIndex - 1] || '' }}
                    </td>
                    <td v-if="favDatabusStore.getConsumers?.length">
                      {{ favDatabusStore.getConsumers[rowIndex - 1] || '' }}
                    </td>
                    <td v-else></td>
                  </tr>
                  </tbody>
                </n-table>
              </template>
            </n-thing>
          </n-scrollbar>
        </div>
      </template>
    </n-split>

    <div class="databus-title-text">
      Please select a topic and consume/produce action
    </div>
  </div>
  <n-split v-if="isInfoIconClicked"
           class="databus-resize-group"
           :min="0.25"
           :max="0.75"
  >
    <template #1>
      <div class="databus-title">
        <div class="databus-title-text">
          Please select a topic and consume/produce action
        </div>
      </div>
    </template>
    <template #2>
      <div class=bus-info-wrap>
        <n-scrollbar style="max-height: 70vh;">
          <n-thing>
            <template #avatar>
              <n-avatar>
                <n-icon color="#4B78E6">
                  <TopicRound/>
                </n-icon>
              </n-avatar>
            </template>
            <template #header>
              <span style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName }}</span>
            </template>
            <template #description>
              {{ favDatabusStore.selectedNodeInfo?.description ?? '' }}
            </template>
            <MonacoEditorTooltip
                :can-edit="false"
                monaco-id="monaco-info"
                color="#231F1F"
                :editor-value="favDatabusStore.selectedNodeInfo.jsonSchema"
            >
            </MonacoEditorTooltip>
            <template #footer>
              <div><span style="color: #FFA24E">Owner:</span> {{ favDatabusStore.selectedNodeInfo.owner }} <br></div>
              <n-table class="table" :bordered="true" :single-line="false" size="small">
                <thead>
                <tr>
                  <th v-if="favDatabusStore.getProducers" style="text-align: center"><span style="color: #8CB4CD">Producers</span></th>
                  <th v-if="favDatabusStore.getConsumers" style="text-align: center"><span style="color: #8CB4CD">Consumers</span></th>
                </tr>
                </thead>
                <tbody>
                <tr v-for="rowIndex in maxRows" :key="rowIndex">
                  <td v-if="favDatabusStore.getProducers?.length">
                    {{ favDatabusStore.getProducers[rowIndex - 1] || '' }}
                  </td>
                  <td v-if="favDatabusStore.getConsumers?.length">
                    {{ favDatabusStore.getConsumers[rowIndex - 1] || '' }}
                  </td>
                  <td v-else></td>
                </tr>
                </tbody>
              </n-table>
            </template>
          </n-thing>
        </n-scrollbar>
      </div>
    </template>
  </n-split>
  <div v-else>
      <router-view></router-view>
  </div>
</template>

<style>
.bus-info-wrap {
  padding: 10px;
}

.databus-env-chooser-wrap {
  padding-right: 10px;
}

.databus-resize-group {
  height: 100vh;
  background-color: #231F1F;
}

.bus-text-wrap {
  user-select: none;
  cursor: pointer;
  border-radius: 10px;
}

.bus-text-wrap.selected {
  background-color: #323030;
}

.bus-text-wrap:hover {
  background-color: #323030;
}

.text {
  margin: 5px 10px;
}

.bodyText {
  margin: 5px 5px 5px 10px;
  flex: 0 1 auto;   /* allow shrinking */
  min-width: 0;
}

.databus-header {
  background-color: #231F1F;
  padding: 10px;
}

.divider {
  height: 1px;
  background-color: #2D2929;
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

.text.disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.databus-title {
  background-color: #231F1F;
  height: 100vh;
  display: flex;               /* establish flex */
  justify-content: center;     /* center horizontally */
  align-items: center;         /* center vertically */
  width: 100%;                 /* fill the parent width */
}

.databus-title-text {
  color: #7D7A79;
}

.bodyText .ellipsis {
  display: block;           /* or inline-block */
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  max-width: 18ch;          /* clip around 18 characters */
}

</style>