<script lang="ts">
import {defineComponent, h, nextTick, onUnmounted, ref} from 'vue'
import type {NodeInfo} from "@/store/fauvoriteServices"
import {TreeNodeOptionsWithJsonSchema, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {NIcon, NInput, TreeOption, TreeOverrideNodeClickBehavior, useNotification} from 'naive-ui'
import Inputter from "@/components/http/Inputter.vue";
import {useServicesStore} from "@/store/services";
import {BookStar24Filled, Add12Filled} from '@vicons/fluent'
import {useDebounceFn} from "@vueuse/core";
import dialogWrap from "@/helpers/dialog_wrap";
import {METHOD_TYPE_COLOR_MAP, METHOD_TYPE_RENDER_ICON} from "@/constant/constant";
import {Kubernetes} from "@vicons/carbon";
import {BriefIcon} from "@/icons";


export default defineComponent({
  name: 'FavouriteServicesTree',
  components: {Inputter, BookStar24Filled, Add12Filled},
  setup() {
    const searchQuery = ref('')
    const favServicesStore = useFavouriteServiceStore()
    const servicesStore = useServicesStore()
    const notification = useNotification()
    const showWarningDialog = dialogWrap();
    const showDropdownRef = ref(false)
    const triggerRender = ref(false)
    const xRef = ref(0)
    const yRef = ref(0)
    const selectedNodeKey = ref({key: '', isMethodNode: false, serviceName: ''})
    const editingNodeKey = ref<string | null>(null);
    const hoveredNodeKey = ref<{ key: string, isMethodNode: boolean } | null>(null);
    const newName = ref("");
    const override: TreeOverrideNodeClickBehavior = ({option}) => {
      if (option.children) {
        return 'toggleExpand'
      }
      return 'default'
    }
    const selectedKeys = ref<(string | number)[]>([]);

    const debounceFetch = useDebounceFn(() => {
      favServicesStore.fetchFavouriteServices(notification)
    }, 1000)

    const unsubSetSelectedService = servicesStore.$onAction(({name, after}) => {
      if (name === "setSelectedService") {
        after(() => {
          debounceFetch()
        });
      }
    });

    const unsubSetSelectedNodeInfoHistory =favServicesStore.$onAction(({name, after}) => {
      if (name === "setSelectedNodeInfoHistoryCurrentIndex") {
        after(() => {
          selectedKeys.value[0] = favServicesStore.selectedNodeInfoHistory[favServicesStore.selectedNodeInfoHistoryCurrentIndex].serviceName + favServicesStore.selectedNodeInfoHistory[favServicesStore.selectedNodeInfoHistoryCurrentIndex].methodName
        });
      }
    });


    function renderLabel({option}: { option: TreeOption }) {
      if (editingNodeKey.value === option.key) {
        return h(NInput, {
          id: `input-${option.key}`,
          value: newName.value,
          size: "small",
          onUpdateValue: (val) => (newName.value = val),
          onBlur: () => saveName(option),
          onKeyup: (e: KeyboardEvent) => {
            if (e.key === "Enter") saveName(option);
          },
        });
      }

      return `${option.label}`
    }

    function renderPrefix({option}: { option: TreeNodeOptionsWithJsonSchema }) {
      // костыль для того чтобы стригерить ре-рендер ноды дерева с нужной свг метода
      if (triggerRender.value) {}

      if (option.nodeInfo) {
        if (!option.nodeInfo.isApico) {
          return h(NIcon, {size: 20}, {
            default: h(BriefIcon)
          });
        }
        return h(NIcon, {color: METHOD_TYPE_COLOR_MAP[option.nodeInfo.methodType], size: 30}, {
          default: METHOD_TYPE_RENDER_ICON[option.nodeInfo.methodType]
        });
      }

      return h(NIcon, {color: '#4B78E6', size: 25}, {default: () => h(Kubernetes)})
    }

    const saveName = async (node: any) => {
      if (newName.value.trim() !== "") {
        try {
          await favServicesStore.updateMethodName(newName.value, notification);
          node.label = newName.value;
          node.key = newName.value;
        } catch (error) {
          console.error("failed to update method name:", error);
        }
      }

      editingNodeKey.value = null;
    };

    const handleKeydown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;

      const isEditable = target.isContentEditable ||
          target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA";
      if (e.key === "Backspace" && !isEditable) {
        e.preventDefault();

        if (hoveredNodeKey.value && editingNodeKey.value === null) {
          if (hoveredNodeKey.value.isMethodNode) {
            favServicesStore.deleteMethod(
                hoveredNodeKey.value.key,
                showWarningDialog,
                notification
            );
          } else {
            favServicesStore.deleteService(
                hoveredNodeKey.value.key,
                showWarningDialog,
                notification
            );
          }
        }
      }
    };

    const nodeProps = ({option}: { option: TreeNodeOptionsWithJsonSchema }) => {
      return {
        tabIndex: 0,
        class: selectedKeys.value.includes(option.key ?? '') ? "selected-node" : "",
        onClick() {
          if (!option.children && option.nodeInfo) {
            favServicesStore.setSelectedNodeInfo(option.nodeInfo as NodeInfo)
            favServicesStore.pushSelectedNodeInfoHistory(option.nodeInfo as NodeInfo)
          }
        },
        onContextmenu(e: MouseEvent) {
          if (!option.children && option.nodeInfo) {
            e.preventDefault()
            showDropdownRef.value = false
            nextTick().then(() => {
              showDropdownRef.value = true
              xRef.value = e.clientX
              yRef.value = e.clientY
              selectedNodeKey.value = {
                key: option.label as string,
                isMethodNode: true,
                serviceName: option.nodeInfo?.serviceName as string
              }
            })
          }
          if (option.children && !option.nodeInfo) {
            e.preventDefault()
            showDropdownRef.value = false
            nextTick().then(() => {
              showDropdownRef.value = true
              xRef.value = e.clientX
              yRef.value = e.clientY
              selectedNodeKey.value = {
                key: option.label as string,
                isMethodNode: false,
                serviceName: option.nodeInfo?.serviceName as string
              }
            })
          }
        },
        ondblclick() {
          if (!option.children && option.nodeInfo) {
            editingNodeKey.value = option.key as string;
            newName.value = option.label as string;
            nextTick(() => {
              document.getElementById(`input-${option.key}`)?.focus();
            });
          }
        },
        onMouseenter(event: MouseEvent) {
          hoveredNodeKey.value = {
            key: (!option.children && option.nodeInfo) ? option.label as string : option.key as string,
            isMethodNode: (!option.children && option.nodeInfo) as boolean,
          };

          const target = event.currentTarget as HTMLElement;
          const textElement = target.querySelector('.n-tree-node-content__text') as HTMLElement;

          if (textElement.clientWidth != textElement.scrollWidth){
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

    const unsubUpdateMethodType = favServicesStore.$onAction(({name, after}) => {
      if (name === "updateMethodType" || name === "handleSelectedServiceAction" || name === "handleSelectedAddingAction") {
        after(() => {
          triggerRender.value = !triggerRender.value;
        });
      }
    });

    onUnmounted(() => {
      unsubSetSelectedService()
      unsubSetSelectedNodeInfoHistory()
      unsubUpdateMethodType()
    });

    return {
      favServicesStore,
      servicesStore,
      notification,
      override,
      nodeProps,
      searchQuery,
      showDropdown: showDropdownRef,
      x: xRef,
      y: yRef,
      showWarningDialog,
      selectedNodeKey,
      renderLabel,
      renderPrefix,
      triggerRender,
      handleKeydown,
      selectedKeys,
    }
  },
  methods: {
    onClickOutside() {
      this.showDropdown = false
    },
    handleMouseOver() {
      this.favServicesStore.setIsMouseInTree(true)
    },
    handleMouseOut() {
      this.favServicesStore.setIsMouseInTree(false)
    },
    handleSelect(key: string | number) {
      this.favServicesStore.setIsMouseInTree(true)
      if (this.selectedNodeKey.isMethodNode) {
        this.favServicesStore.handleSelectedMethodAction(key as string,
            this.selectedNodeKey.serviceName,
            this.selectedNodeKey.key,
            this.showWarningDialog,
            this.notification)
      } else {
        this.favServicesStore.handleSelectedServiceAction(key as string,
            this.selectedNodeKey.key,
            this.showWarningDialog,
            this.notification)
      }
      this.showDropdown = false
    },
    handleSelectAdding(key: string | number) {
      this.favServicesStore.setIsMouseInTree(true)
      this.favServicesStore.handleSelectedAddingAction(key as string,
          this.selectedNodeKey.serviceName,
          this.selectedNodeKey.key,
          this.showWarningDialog,
          this.notification)
      this.showDropdown = false
    }
  },
  computed: {
    dropDownOptions() {
      return this.selectedNodeKey.isMethodNode ? this.favServicesStore.methodsActionList : this.favServicesStore.servicesActionList
    }
  },
  mounted() {
    window.addEventListener("keydown", this.handleKeydown);

    this.favServicesStore.fetchFavouriteServices(this.notification)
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
                placeholder="📦 Favourite services"
                hoverPlaceholder="Enter service or method"
                v-model="searchQuery">
        <NIcon>
          <BookStar24Filled/>
        </NIcon>
      </Inputter>
    </div>
    <n-dropdown trigger="hover"
                :options="favServicesStore.addingActionList"
                @select="handleSelectAdding">
      <n-button
          text class="rotating-button"
          style="font-size: 28px">
        <n-icon>
          <Add12Filled class="rotating-icon" />
        </n-icon>
      </n-button>
    </n-dropdown>
  </n-flex>
  <n-tree @mouseover="handleMouseOver"
          @mouseout="handleMouseOut"
          class="tree"
          ref="tree"
          :show-line="true"
          block-line
          :data="favServicesStore.treeData"
          :node-props="nodeProps"
          :pattern="searchQuery"
          :show-irrelevant-nodes="false"
          :override-default-node-click-behavior="override"
          :render-label="renderLabel"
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

.n-tree-node-content__text{
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.selected-node {
  background-color: #2E3B36 !important;
  border-radius: 4px;
}

</style>