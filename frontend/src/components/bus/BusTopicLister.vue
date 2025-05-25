<script lang="ts">
import useConfig from "@/hooks/useConfig";
import {BusInfo, useDatabusStore} from "@/store/databus";
import {useNotification} from "naive-ui";
import {QuestionCircle20Regular, StarEmphasis20Regular} from '@vicons/fluent'
import {TopicRound} from "@vicons/material";
import Inputter from "@/components/http/Inputter.vue";
import {onUnmounted, ref} from "vue";
import MonacoEditor from "@/components/http/MonacoEditor.vue";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";

export default {
  props: {
    busType: {
      type: String,
      default: '',
    }
  },
  name: 'BusTopicLister',
  components: {MonacoEditorTooltip, MonacoEditor, Inputter, StarEmphasis20Regular, QuestionCircle20Regular, TopicRound},
  setup(props) {
    // config
    const {theme, changeTheme} = useConfig()
    const databusStore = useDatabusStore()
    const notification = useNotification()
    const searchQuery = ref('')
    const isLoaded = ref(false)
    const isSkeletonVisible = ref(true)

    const unsub = databusStore.$onAction(({name, after}) => {
      if (name === "fetchTopicInfo") {
        after(() => {
          if (databusStore.selectedTopicName != '') {
            isLoaded.value = true
            isSkeletonVisible.value = false
          }
        });
      }
    });

    onUnmounted(() => {
      unsub();
    });

    return {
      theme,
      changeTheme,
      searchQuery,
      databusStore,
      notification,
      QuestionCircle20Regular,
      TopicRound,
      isLoaded,
      isSkeletonVisible,
      ...props,
    };
  },
  computed: {
    filteredBusInfo() {
      const query = this.searchQuery.toLowerCase()

      return Object.values(this.databusStore.topicNameToBusInfo)
          .filter(busInfo =>
              busInfo.topicName.toLowerCase().includes(query)
          )
          .sort((a, b) => {
            // exact matches first
            const aExact = a.topicName.toLowerCase() === query ? 0 : 1
            const bExact = b.topicName.toLowerCase() === query ? 0 : 1
            return aExact - bExact
          })
          .slice(0, 20)
    },
    maxRows() {
      return Math.max(this.databusStore.getProducers?.length, this.databusStore.getConsumers?.length)
    }
  },
  methods: {
    handleClick(busInfo: BusInfo) {
      this.databusStore.setSelectedBusInfo(busInfo, this.notification)
    },
    handleToolTipClick(topicName: string) {
      if (!this.isLoaded) {
        this.isSkeletonVisible = true
        console.log('handle tool tip', this.isLoaded)
        this.databusStore.fetchTopicInfo(topicName, this.notification)
      } else {
        this.isLoaded = false
        this.isSkeletonVisible = false
      }
    },
  },
  mounted() {
    this.databusStore.fetchTopicsList(this.notification);
  }
};
</script>

<template>
  <div class="collapse-wrap">
    <n-collapse class="collapse">
      <n-collapse-item title="Search topics in Databus"
                       name="1"
      >
        <Inputter class="inputter"
                  placeholder="Search 🔎"
                  hoverPlaceholder="Enter topic name"
                  v-model="searchQuery"
                  :round="false">
        </Inputter>
        <n-scrollbar style="max-height: 137px;
              border-bottom-left-radius: 15px;
              border-bottom-right-radius: 15px;">
          <n-list class="list"
                  hoverable
                  clickable>
            <n-list-item class="list-item"
                         v-for="busInfo in filteredBusInfo"
                         :key="busInfo.topicName"
                         @click="handleClick(busInfo)"
            >
              <NFlex class="topic-row" justify="space-between">
                <div class="topic-name">
                  {{ busInfo.topicName }}
                </div>
                <n-popover
                    placement="bottom"
                    trigger="click"
                    @update:show="handleToolTipClick(busInfo.topicName)"
                >
                    <template #trigger>
                      <n-icon class="question-icon"
                              :size=20
                              @click.stop
                      >
                        <QuestionCircle20Regular/>
                      </n-icon>
                    </template>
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
                        <span style="color: #DCDE52">{{ busInfo.topicName }}</span>
                      </template>
                      <template #description>
                        {{ busInfo.description }}
                      </template>
                      <div v-if="!isLoaded && isSkeletonVisible">
                        <n-skeleton text :repeat="3"/>
                        <n-skeleton text style="width: 60%"/>
                      </div>
                      <div v-else>
                        <MonacoEditorTooltip
                            :can-edit="false"
                            monaco-id="monaco-tooltip"
                            :editor-value="databusStore.getTopicSchema"
                            color="#2C2827"
                        >
                        </MonacoEditorTooltip>
                      </div>
                      <template #footer>
                        <n-skeleton v-if="!isLoaded && isSkeletonVisible" text :repeat="1"/>
                        <div v-else><span style="color: #FFA24E">Owner:</span> {{ busInfo.owner }} <br>
                        </div>
                        <n-skeleton v-if="!isLoaded && isSkeletonVisible" text :repeat="2"/>
                        <n-table v-else class="table" :bordered="true" :single-line="false" size="small">
                          <thead>
                          <tr>
                            <th v-if="databusStore.getProducers" style="text-align: center"><span style="color: #8CB4CD">Producers</span></th>
                            <th v-if="databusStore.getConsumers" style="text-align: center"><span style="color: #8CB4CD">Consumers</span></th>
                          </tr>
                          </thead>
                          <tbody>
                          <tr v-for="rowIndex in maxRows" :key="rowIndex">
                            <td v-if="databusStore.getProducers?.length">
                              {{ databusStore.getProducers[rowIndex - 1] || '' }}
                            </td>
                            <td v-if="databusStore.getConsumers?.length">
                              {{ databusStore.getConsumers[rowIndex - 1] || '' }}
                            </td>
                            <td v-else></td>
                          </tr>
                          </tbody>
                        </n-table>
                      </template>
                    </n-thing>
                  </n-scrollbar>
                </n-popover>
                <n-icon class="star-icon"
                        :class="{ 'active': busInfo.isFavourite }"
                        size="20"
                        icon-color="#0e7a0d"
                >
                  <StarEmphasis20Regular/>
                </n-icon>
              </NFlex>
            </n-list-item>
          </n-list>
        </n-scrollbar>
      </n-collapse-item>
    </n-collapse>
  </div>
</template>

<style scoped>
.list-item :deep(.n-list-item__main) {
  min-width: 0 !important;
}

.table {
  margin-top:10px
}

/* THIS is the magic: flex basis 0 + min-width 0 */
.topic-name {
  flex: 1 1 0; /* grow=1, shrink=1, basis=0 */
  min-width: 0; /* allow it to get narrower than its content */

  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.star-icon.active {
  color: #73DC8C;
}

.inputter {
  background-color: #2C2827;
  border-top-left-radius: 15px;
  border-top-right-radius: 15px;
}

.list {
  background-color: #2C2827;
  border-bottom-left-radius: 15px;
  border-bottom-right-radius: 15px;
}

.collapse-wrap {
  margin-bottom: 20px;
}

.question-icon:hover {
  transform: scale(1.1); /* Slight zoom effect */
  opacity: 0.8; /* Optional fade effect */
  color: #72DD8B;
}

</style>