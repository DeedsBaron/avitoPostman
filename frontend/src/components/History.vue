<script lang="ts">
import useConfig from "@/hooks/useConfig";
import {useNotification} from "naive-ui";
import {StarEmphasis20Regular} from '@vicons/fluent'
import Inputter from "@/components/Inputter.vue";
import {ref} from "vue";
import {EnvToUrlMap, History, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response"
import {LOCAL, METHOD_TYPE_COLOR_MAP, METHOD_TYPE_RENDER_ICON, PROD, STAGING} from "@/constant/constant";
import {Kubernetes} from "@vicons/carbon";
import {BriefIcon} from "@/icons";

export default {
  name: 'History',
  components: {Inputter, StarEmphasis20Regular, Kubernetes, METHOD_TYPE_COLOR_MAP, METHOD_TYPE_RENDER_ICON, BriefIcon},
  setup() {
    // config
    const {theme, changeTheme} = useConfig()
    const favStore = useFavouriteServiceStore()
    const respStore = useResponseStore()
    const notification = useNotification()
    const selectedItem = ref<History | null>(null);
    const searchQuery = ref('')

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
      handleKeydown,
      searchQuery,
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
  },
  methods: {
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
        <n-scrollbar style="max-height: 85vh;
              border-bottom-left-radius: 15px;
              border-bottom-right-radius: 15px;">
          <n-list class="list"
                  hoverable
                  clickable
                  :show-divider="true">
            <n-list-item class="list-item"
                         v-for="(h) in history"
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
                   <div class="thing-header"
                         :title="h.serviceName">
                      {{ h.serviceName }}
                   </div>
                </template>
                <template #description>
                  <div class="thing-description"
                       :title="h.methodName">
                    {{ h.methodName }}
                  </div>
                </template>
                <div class="thing-content"
                     :title="h.createdAt">
                  {{ h.createdAt }}
                </div>
              </n-thing>
            </n-list-item>
          </n-list>
        </n-scrollbar>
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

</style>