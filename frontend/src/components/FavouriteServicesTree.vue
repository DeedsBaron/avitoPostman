<script lang="ts">
import {defineComponent, onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {TreeNodeOptionsWithJsonSchema, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import type {TreeOverrideNodeClickBehavior} from 'naive-ui'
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
    const treeRef = ref<HTMLElement | null>(null)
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
      }
    }

    return {
      favServicesStore,
      servicesStore,
      notification,
      override,
      nodeProps,
      searchQuery,
      treeRef,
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
</template>

<style>
</style>