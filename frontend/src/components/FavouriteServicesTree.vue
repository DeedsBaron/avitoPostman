<script lang="ts">
import {defineComponent, nextTick, ref, h} from 'vue'
import {TreeNodeOptionsWithJsonSchema, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {NInput, TreeOption, TreeOverrideNodeClickBehavior, useDialog} from 'naive-ui'
import {useNotification} from "naive-ui";
import Inputter from "@/components/Inputter.vue";
import {useServicesStore} from "@/store/services";
import {BookStar24Filled} from '@vicons/fluent'
import {useDebounceFn} from "@vueuse/core";
import dialogWrap from "@/helpers/dialog_wrap";


export default defineComponent({
  name: 'FavouriteServicesTree',
  components: {Inputter, BookStar24Filled},
  setup() {
    const searchQuery = ref('')
    const favServicesStore = useFavouriteServiceStore()
    const servicesStore = useServicesStore()
    const notification = useNotification()
    const showWarningDialog  = dialogWrap();
    const showDropdownRef = ref(false)
    const xRef = ref(0)
    const yRef = ref(0)
    const selectedNodeKey = ref('')
    const editingNodeKey = ref<string | null>(null);
    const hoveredNodeKey = ref<{ key: string, isMethodNode: boolean } | null>(null);
    const newName = ref("");
    const override: TreeOverrideNodeClickBehavior = ({option}) => {
      if (option.children) {
        return 'toggleExpand'
      }
      return 'default'
    }

    const debounceFetch = useDebounceFn(() => {
      console.log('debounced')
      favServicesStore.fetchFavouriteServices(notification)
    }, 400)

    servicesStore.$onAction(({ name, after }) => {
      if (name === "setSelectedService") {
        after(() => {
          console.log('service store watcher setSelectedService')
          debounceFetch()
        });
      }
    });


    function renderLabel({ option }: { option: TreeOption }) {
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
      if (hoveredNodeKey.value && editingNodeKey.value == null) {
        favServicesStore.setIsMouseInTree(true)
        switch (e.key) {
          case "Backspace":
            if (hoveredNodeKey.value.isMethodNode) {
              favServicesStore.deleteMethod(hoveredNodeKey.value.key, showWarningDialog, notification);
            } else {
              favServicesStore.deleteService(hoveredNodeKey.value.key, showWarningDialog, notification);
            }
            break;
        }
        console.log(`Key pressed: ${e.key} on hovered node: ${hoveredNodeKey.value}`);
      }
    };

    const nodeProps = ({option}: { option: TreeNodeOptionsWithJsonSchema }) => {
      return {
        tabIndex: 0,
        onClick() {
          if (!option.children && option.jsonSchema) {
            favServicesStore.setSelected(
                option.jsonSchema,
                option.key as string,
                option.serviceName ? option.serviceName : '',
                option.headers ? option.headers : [],
            )
          }
        },
        onContextmenu(e: MouseEvent) {
          if (!option.children && option.jsonSchema) {
            e.preventDefault()
            showDropdownRef.value = false
            nextTick().then(() => {
              showDropdownRef.value = true
              xRef.value = e.clientX
              yRef.value = e.clientY
              selectedNodeKey.value = option.key as string
            })
          }
        },
        ondblclick() {
          if (!option.children && option.jsonSchema) {
            editingNodeKey.value = option.key as string;
            newName.value = option.label as string;
            nextTick(() => {
              document.getElementById(`input-${option.key}`)?.focus();
            });
          }
        },
        onMouseenter() {
          hoveredNodeKey.value = {
            key: option.key as string,
            isMethodNode: (!option.children && option.jsonSchema) as boolean,
          };
          favServicesStore.setIsMouseInTree(true)
        },
        onMouseleave() {
          hoveredNodeKey.value = null;
        },
      }
    }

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
      handleKeydown,
    }
  },
  methods: {
    onClickOutside() {
      this.showDropdown = false
    },
    handleSelect(key: string | number) {
      this.favServicesStore.setIsMouseInTree(true)
      this.favServicesStore.handleSelectedMethodAction(key as string, this.selectedNodeKey, this.showWarningDialog, this.notification)
      this.showDropdown = false
    }
  },
  mounted() {
    window.addEventListener("keydown", this.handleKeydown);

    this.favServicesStore.fetchFavouriteServices(this.notification)
  },
})
</script>

<template>
  <Inputter class="inputter"
            placeholder="📦 Favourite services"
            hoverPlaceholder="Enter service or method"
            v-model="searchQuery">
    <NIcon>
      <BookStar24Filled/>
    </NIcon>
  </Inputter>
  <n-tree
      ref="tree"
      :show-line="true"
      block-line
      :data="favServicesStore.treeData"
      :node-props="nodeProps"
      :pattern="searchQuery"
      :show-irrelevant-nodes="false"
      :override-default-node-click-behavior="override"
      :render-label="renderLabel"
  />
  <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="x"
      :y="y"
      :options="favServicesStore.methodsActionList"
      :show="showDropdown"
      :on-clickoutside="onClickOutside"
      @select="handleSelect"
  />
</template>

<style>

.n-tree-node:focus {
  outline: none;
}

.n-tree-node:focus-visible {
  outline: none;
}
</style>