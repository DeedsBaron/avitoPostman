<script lang="ts">
import {defineComponent, ref} from 'vue'
import {TreeNodeOptionsWithJsonSchema, useFavouriteServiceStore} from "@/store/fauvoriteServices";
import type {TreeOverrideNodeClickBehavior} from 'naive-ui'
import {useNotification} from "naive-ui";
import Inputter from "@/components/Inputter.vue";
import {useServicesStore} from "@/store/services";

export default defineComponent({
  name: 'FavouriteServicesTree',
  components: {Inputter},
  setup() {
    const searchQuery = ref('')
    const favServicesStore = useFavouriteServiceStore()
    const servicesStore = useServicesStore()
    const notification = useNotification()
    const override: TreeOverrideNodeClickBehavior = ({option}) => {
      if (option.children) {
        return 'toggleExpand'
      }
      return 'default'
    }

    servicesStore.$subscribe(() => {
      console.log('service store watcher')
      favServicesStore.fetchFavouriteServices(notification)

    });

    const nodeProps = ({option}: { option: TreeNodeOptionsWithJsonSchema }) => {
      return {
        onClick() {
          if (!option.children) {
            favServicesStore.setSelectedJsonSchema(
                option.jsonSchema ? option.jsonSchema : '',
                option.key as string,
                option.serviceName ? option.serviceName : '',
            )
          }
        }
      }
    }

    return {
      favServicesStore,
      notification,
      override,
      nodeProps,
      searchQuery,
    }
  },
  mounted() {
    this.favServicesStore.fetchFavouriteServices(this.notification)
  }
})
</script>

<template>
  <Inputter class="inputter" placeholder="Favourite services" hoverPlaceholder="Enter service name or method"
            v-model="searchQuery"></Inputter>
  <n-tree :show-line="true" block-line :data="favServicesStore.treeData" virtual-scroll style="height: 320px"
          :override-default-node-click-behavior="override" :node-props="nodeProps" :pattern="searchQuery"
          :show-irrelevant-nodes="false" :default-expanded-keys="['Favourite services']"/>
</template>

<style>

</style>