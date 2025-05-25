<script lang="ts">
import useConfig from "@/hooks/useConfig";
import {useNotification} from "naive-ui";
import {StarEmphasis20Regular} from '@vicons/fluent'
import Inputter from "@/components/http/Inputter.vue";
import {ref, watch} from "vue";
import {EnvToUrlMap, History, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response"
import {LOCAL, METHOD_TYPE_COLOR_MAP, METHOD_TYPE_RENDER_ICON, PROD, STAGING} from "@/constant/constant";
import {Kubernetes} from "@vicons/carbon";
import {BriefIcon} from "@/icons";
import {ENV_LIST,} from "@/constant/constant";

export default {
  name: 'History',
  components: {Inputter, StarEmphasis20Regular, Kubernetes, METHOD_TYPE_COLOR_MAP, METHOD_TYPE_RENDER_ICON, BriefIcon, ENV_LIST},
  setup() {
    // config
    const {theme, changeTheme} = useConfig()
    const favStore = useFavouriteServiceStore()
    const respStore = useResponseStore()
    const notification = useNotification()
    const selectedItem = ref<History | null>(null);
    const searchQuery = ref('')
    const page = ref(1)
    const pageSize = 6

    const handleKeydown = (e: KeyboardEvent) => {
      if (e.metaKey) {
        if (e.key === 'ArrowRight') {
          e.preventDefault();
          if (favStore.selectedNodeInfoHistoryCurrentIndex + 1 < favStore.selectedNodeInfoHistory.length) {
            favStore.setSelectedNodeInfoHistoryCurrentIndex(favStore.selectedNodeInfoHistoryCurrentIndex+1)
            favStore.setSelectedNodeInfo(favStore.selectedNodeInfoHistory[favStore.selectedNodeInfoHistoryCurrentIndex])
          }
        } else if (e.key === 'ArrowLeft') {
          e.preventDefault();
          if (favStore.selectedNodeInfoHistoryCurrentIndex - 1 >= 0) {
            favStore.setSelectedNodeInfoHistoryCurrentIndex(favStore.selectedNodeInfoHistoryCurrentIndex-1)
            favStore.setSelectedNodeInfo(favStore.selectedNodeInfoHistory[favStore.selectedNodeInfoHistoryCurrentIndex])
          }
        }
      }
    }

    const handleLoad = () => {
      page.value += 1
    }

    watch(searchQuery, () => {
      page.value = 1;
    });

    return {
      theme,
      changeTheme,
      favStore,
      notification,
      selectedItem,
      respStore,
      Kubernetes,
      METHOD_TYPE_COLOR_MAP,
      METHOD_TYPE_RENDER_ICON,
      BriefIcon,
      ENV_LIST,
      handleKeydown,
      searchQuery,
      page,
      pageSize,
      handleLoad,
    };
  },
  computed: {
    history() {
      if (!this.searchQuery.trim())
        return this.favStore.history;

      const query = this.searchQuery.toLowerCase();

      return this.favStore.history.filter(item =>
          item.serviceName.toLowerCase().includes(query) ||
          item.methodName.toLowerCase().includes(query)
      );
    },
    displayedHistoryItems(): History[] {
      return this.history.slice(0, this.page * this.pageSize);
    },
  },
  methods: {
    isProdEnv(envKey: string) {
      return envKey == PROD
    },
    env(envKey: string) {
      return ENV_LIST.find((i) => i.key === envKey)?.label || ''
    },
    handleClick(item: History) {
      this.selectedItem = item;
      this.favStore.setSelectedNodeInfo({
        serviceIndex: 0,
        methodIndex: 0,
        methodName: item.methodName,
        methodType: item.methodType,
        isApico: item.isApico,
        serviceName: item.serviceName,
        jsonSchema: item.jsonSchema,
        headers: item.headers,
        envToUrlMap: {
          local: item.env == LOCAL ? item.url : null,
          staging: item.env == STAGING ? item.url : null,
          prod: item.env == PROD ? item.url : null,
        } as EnvToUrlMap,
        fieldsInfo: item.fieldsInfo,
        env: item.env,
        isHistory: true,
      })
      this.respStore.setResponse({
        JsonSchema: item.responseJsonSchema,
        ResponseTime: item.responseTime,
        StatusCode: item.responseStatusCode,
      })
    }
  },
  mounted() {
    this.favStore.fetchHistory(this.notification)
    window.addEventListener("keydown", this.handleKeydown);
  },
  unmounted() {
    window.removeEventListener("keydown", this.handleKeydown);
  }
};
</script>

<template>
  <div class="collapse-wrap">
    <n-collapse class="collapse">
      <n-collapse-item title="History"
                       name="1">
        <Inputter class="inputter"
                  placeholder="Search 🔎"
                  hoverPlaceholder="Enter service or method"
                  v-model="searchQuery"
                  :round="false"></Inputter>
        <n-infinite-scroll
            :distance="pageSize"
            @load="handleLoad"
              style="max-height: 85vh;
              border-bottom-left-radius: 15px;
              border-bottom-right-radius: 15px;" >
          <n-list class="list"
                  hoverable
                  clickable
                  :show-divider="true">
            <n-list-item class="list-item"
                         v-for="(h) in displayedHistoryItems"
                         :key="h.id"
                         @click="handleClick(h)"
                         :class="{
                            selected: selectedItem != null && selectedItem.id === h.id,
                         }
            ">
              <n-thing class="thing"
                       content-indented>
                <template #avatar>
                  <n-avatar>
                    <n-icon :color="h.isApico ? METHOD_TYPE_COLOR_MAP[h.methodType] : ''">
                      <component :is="h.isApico ? METHOD_TYPE_RENDER_ICON[h.methodType] : BriefIcon"/>
                    </n-icon>
                  </n-avatar>
                </template>
                <template #header>
                  <n-flex
                      :wrap="false"
                      justify="space-between"
                      style="width: 100%"
                  >
                    <div class="thing-header"
                         :title="h.serviceName">
                      {{ h.serviceName }}
                    </div>
                    <div class="history-button"
                         :class="isProdEnv(h.env) ? 'prod' : 'non-prod'"
                    >
                      <span class="history-button-text"> {{ env(h.env) }}</span>
                    </div>
                  </n-flex>
                </template>
                <template #description>
                  <n-flex
                      :wrap="false"
                      justify="space-between"
                      style="width: 100%"
                      align="center"
                  >
                    <div class="thing-description"
                         :title="h.methodName">
                      {{ h.methodName }}
                    </div>
                    <div class="history-status-code"
                         :class="h.responseStatusCode != 200 ? 'history-status-code-not-200' : ''">
                      {{ h.responseStatusCode }}
                    </div>
                  </n-flex>
                </template>
                <div class="thing-content"
                     :title="h.createdAt">
                  {{ h.createdAt }}
                </div>
              </n-thing>
            </n-list-item>
          </n-list>
        </n-infinite-scroll>
      </n-collapse-item>
    </n-collapse>
  </div>
</template>

<style scoped>

.list {
  background-color: #2C2827;
  border-bottom-left-radius: 15px;
  border-bottom-right-radius: 15px;
}

.collapse-wrap {
  margin-bottom: 20px;
}

.list-item {
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-item.selected {
  background-color: #2E3B36 !important;
}

.n-avatar {
  background-color: transparent !important;
}

.thing {
  overflow: hidden !important;
  text-overflow: ellipsis !important;
  white-space: nowrap !important;
}

.thing-header, .thing-description, .thing-content {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:deep .n-thing-main {
  overflow: hidden !important;
  text-overflow: ellipsis !important;
  white-space: nowrap !important;
}

:deep .n-thing-header {
  overflow: hidden !important;
  text-overflow: ellipsis !important;
  white-space: nowrap !important;
}

:deep .n-thing-header__title {
  overflow: hidden !important;
  text-overflow: ellipsis !important;
  white-space: nowrap !important;
  width: 100%;
}

.n-avatar .n-icon {
  font-size: 25px !important;
}

.n-thing .n-thing-main .n-thing-header .n-thing-header__title {
  font-size: 15px !important;
}

.inputter {
  background-color:#2C2827;
  border-top-left-radius: 15px;
  border-top-right-radius: 15px;
}

.history-button.prod {
  background-color: #FFA24E;
}

.history-button {
  color: black;
  background-color: #73DC8C;
  border-radius: 15px;
  padding: 0 14px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.history-button-text {
  font-size: 13px;
}

.history-status-code {
  color: #73DC8C;
  margin: 5px 5px 5px 10px;
  user-select: none;
}

.history-status-code.history-status-code-not-200 {
  color: #FFA24E;
}

</style>