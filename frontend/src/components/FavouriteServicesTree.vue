<script lang="ts">
import {defineComponent, nextTick, onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {TreeNodeOptionsWithJsonSchema, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {TreeOverrideNodeClickBehavior, useDialog} from 'naive-ui'
import {useNotification} from "naive-ui";
import Inputter from "@/components/Inputter.vue";
import {useServicesStore} from "@/store/services";
import {BookStar24Filled} from '@vicons/fluent'
import {useDebounceFn} from "@vueuse/core";

export default defineComponent({
  name: 'FavouriteServicesTree',
  components: {Inputter, BookStar24Filled},
  setup() {
    const searchQuery = ref('')
    const favServicesStore = useFavouriteServiceStore()
    const servicesStore = useServicesStore()
    const notification = useNotification()
    const dialog = useDialog()
    const showDropdownRef = ref(false)
    const xRef = ref(0)
    const yRef = ref(0)
    const selectedNodeKey = ref('')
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

    const nodeProps = ({option}: { option: TreeNodeOptionsWithJsonSchema }) => {
      return {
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
        }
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
      dialog,
      selectedNodeKey
    }
  },
  methods: {
    onClickOutside() {
      this.showDropdown = false
    },
    handleSelect(key: string | number) {
      this.favServicesStore.handleSelectedMethodAction(key as string, this.selectedNodeKey, this.dialog, this.notification)
    }
  },
  mounted() {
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
</style>