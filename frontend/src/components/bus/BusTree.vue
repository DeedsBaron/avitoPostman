<script lang="ts">
import {defineComponent, h, nextTick, onUnmounted, ref} from 'vue'
import {DatabusNodeInfo, TreeNodeOptionsWithDatabusNodeInfo, useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import {NIcon, TreeOverrideNodeClickBehavior, useNotification} from 'naive-ui'
import Inputter from "@/components/http/Inputter.vue";
import {Add12Filled, BookStar24Filled} from '@vicons/fluent'
import dialogWrap from "@/helpers/dialog_wrap";
import {TopicRound} from "@vicons/material";
import {useDatabusStore} from "@/store/databus";

export default defineComponent({
  props: {
    busType: {
      type: String,
      default: '',
    }
  },
  name: 'BusTree',
  components: {Inputter, BookStar24Filled, Add12Filled},
  setup(props) {
    const searchQuery = ref('')
    const favDatabusStore = useFavouriteDatabusStore()
    const databusStore = useDatabusStore()
    const notification = useNotification()
    const showWarningDialog = dialogWrap();
    const showDropdownRef = ref(false)
    const triggerRender = ref(false)
    const xRef = ref(0)
    const yRef = ref(0)
    const selectedNodeKey = ref({key: '', topicName: ''})
    const hoveredNodeKey = ref<{ key: string, isMethodNode: boolean } | null>(null);

    const override: TreeOverrideNodeClickBehavior = ({option}) => {
      if (option.children) {
        return 'toggleExpand'
      }
      return 'default'
    }
    const selectedKeys = ref<(string | number)[]>([]);

    const unsubSetSelectedService = databusStore.$onAction(({name, after}) => {
      if (name === "setSelectedBusInfo") {
        after(() => {
          favDatabusStore.fetchFavouriteBus(props.busType, notification)
        });
      }
    });

    function renderPrefix({option}: { option: TreeNodeOptionsWithDatabusNodeInfo }) {
      return h(NIcon, {color: '#4B78E6', size: 25}, {default: () => h(TopicRound)})
    }

    const handleKeydown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;

      const isEditable = target.isContentEditable ||
          target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA";
      if (e.key === "Backspace" && !isEditable) {
        e.preventDefault();

        if (hoveredNodeKey.value) {
          favDatabusStore.deleteTopic(
              props.busType,
              hoveredNodeKey.value.key,
              showWarningDialog,
              notification
          );
        }
      }
    };

    const nodeProps = ({option}: { option: TreeNodeOptionsWithDatabusNodeInfo }) => {
      return {
        tabIndex: 0,
        class: selectedKeys.value.includes(option.key ?? '') ? "selected-node" : "",
        onClick() {
          if (!option.children && option.nodeInfo) {
            favDatabusStore.setSelectedNodeInfo(option.nodeInfo as DatabusNodeInfo)
          }
        },
        onContextmenu(e: MouseEvent) {
          if (option.children && !option.nodeInfo) {
            e.preventDefault()
            showDropdownRef.value = false
            nextTick().then(() => {
              showDropdownRef.value = true
              xRef.value = e.clientX
              yRef.value = e.clientY
              selectedNodeKey.value = {
                key: option.label as string,
                topicName: option.nodeInfo?.topicName as string
              }
            })
          }
        },
        onMouseenter(event: MouseEvent) {
          hoveredNodeKey.value = {
            key: (!option.children && option.nodeInfo) ? option.label as string : option.key as string,
            isMethodNode: (!option.children && option.nodeInfo) as boolean,
          };

          const target = event.currentTarget as HTMLElement;
          const textElement = target.querySelector('.n-tree-node-content__text') as HTMLElement;

          if (textElement.clientWidth != textElement.scrollWidth) {
            target.setAttribute('title', option.label as string); // Set title only if overflow
          }
        },
        onMouseleave(event: MouseEvent) {
          hoveredNodeKey.value = null;

          const target = event.currentTarget as HTMLElement;
          target.removeAttribute('title');
        },
      }
    }

    // const unsubUpdateMethodType = favDatabusStore.$onAction(({name, after}) => {
    //   if (name === "updateMethodType" || name === "handleSelectedServiceAction" || name === "handleSelectedAddingAction") {
    //     after(() => {
    //       triggerRender.value = !triggerRender.value;
    //     });
    //   }
    // });

    onUnmounted(() => {
      unsubSetSelectedService()
      // unsubSetSelectedNodeInfoHistory()
      // unsubUpdateMethodType()
    });

    return {
      databusStore,
      favDatabusStore,
      notification,
      override,
      nodeProps,
      searchQuery,
      showDropdown: showDropdownRef,
      x: xRef,
      y: yRef,
      showWarningDialog,
      selectedNodeKey,
      renderPrefix,
      triggerRender,
      handleKeydown,
      selectedKeys,
      ...props,
    }
  },
  methods: {
    onClickOutside() {
      this.showDropdown = false
    },
    handleMouseOver() {
      this.favDatabusStore.setIsMouseInTree(true)
    },
    handleMouseOut() {
      this.favDatabusStore.setIsMouseInTree(false)
    },
    handleSelect(key: string | number) {
      this.favDatabusStore.setIsMouseInTree(true)
      this.favDatabusStore.handleSelectedBusTopicAction(key as string,
          this.busType,
          this.selectedNodeKey.key,
          this.showWarningDialog,
          this.notification)
      this.showDropdown = false
    },
    handleSelectAdding(key: string | number) {
      this.favDatabusStore.setIsMouseInTree(true)
      this.favDatabusStore.handleSelectedBusTopicAction(key as string,
          this.busType,
          this.selectedNodeKey.topicName,
          this.showWarningDialog,
          this.notification)
      this.showDropdown = false
    }
  },
  computed: {
    dropDownOptions() {
      return this.favDatabusStore.topicsActionList
    }
  },
  mounted() {
    window.addEventListener("keydown", this.handleKeydown);

    this.favDatabusStore.fetchFavouriteBus(this.busType,this.notification)
  },
  unmounted() {
    window.removeEventListener("keydown", this.handleKeydown);
  }
})
</script>

<template>
  <n-flex
      justify="space-between"
      :wrap="false"
      align="center"
      :size="'small'"
  >
    <div class="left-input-wrap">
      <Inputter class="inputter"
                placeholder="📦 Favourite topics"
                hoverPlaceholder="Enter service or method"
                v-model="searchQuery">
        <NIcon>
          <BookStar24Filled/>
        </NIcon>
      </Inputter>
    </div>
  </n-flex>
  <n-tree @mouseover="handleMouseOver"
          @mouseout="handleMouseOut"
          class="tree"
          ref="tree"
          :show-line="true"
          block-line
          :data="favDatabusStore.treeData"
          :node-props="nodeProps"
          :pattern="searchQuery"
          :show-irrelevant-nodes="false"
          :override-default-node-click-behavior="override"
          :render-prefix="renderPrefix"
          :keyboard="false"
          v-model:selected-keys="selectedKeys"
  />
  <n-dropdown placement="bottom-start"
              trigger="manual"
              :x="x"
              :y="y"
              :options="dropDownOptions"
              :show="showDropdown"
              :on-clickoutside="onClickOutside"
              @select="handleSelect"
  />
</template>

<style>

.tree {
  user-select: none;
  padding-top: 5px;
}

.n-tree-node:focus {
  outline: none;
}

.n-tree-node:focus-visible {
  outline: none;
}


.rotating-button {
  color: #404043;
  margin-right: 4px;
  --n-color-pressed: #73DC8C !important;
}

.rotating-icon {
  display: inline-block; /* Necessary for transform to work */
  transition: transform 0.7s ease-in-out; /* Smooth rotation animation */
}

/* Trigger the rotation on button hover */
.rotating-button:hover .rotating-icon {
  transform: rotate(90deg);
  color: #73DC8C;
}

.left-input-wrap .n-input {
  --n-color: #2C2827 !important;
}

.left-input-wrap {
  width: 100%;
}

.n-tree-node-content__text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.selected-node {
  background-color: #2E3B36 !important;
  border-radius: 4px;
}

</style>