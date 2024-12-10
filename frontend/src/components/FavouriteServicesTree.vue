<script lang="ts">
import {defineComponent, onBeforeUnmount, onMounted, ref, watch} from 'vue'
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
    const treeRef = ref<HTMLElement | null>(null)
    const override: TreeOverrideNodeClickBehavior = ({option}) => {
      if (option.children) {
        return 'toggleExpand'
      }
      return 'default'
    }

    servicesStore.$onAction(({ name, after }) => {
      if (name === "setSelectedService") {
        after(() => {
          console.log('service store watcher setSelectedService')
          favServicesStore.fetchFavouriteServices(notification)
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

    const handleKeyPress = (event: any) => {
      if (treeRef.value !== null && treeRef.value.contains(event.target)) {
        console.log('Key pressed inside component:', event.key);
      }
    };

    onMounted(() => {
      if (treeRef.value) {
        treeRef.value.addEventListener('keydown', handleKeydown);
      }
    });

    onBeforeUnmount(() => {
      if (treeRef.value) {
        treeRef.value.removeEventListener('keydown', handleKeydown);
      }
    });

    const handleKeydown = (event: KeyboardEvent) => {
      if (treeRef.value && treeRef.value.contains(document.activeElement)) {
        console.log('Key pressed:', event.key);
      }
    };

    return {
      favServicesStore,
      servicesStore,
      notification,
      override,
      nodeProps,
      searchQuery,
      treeRef,
      handleKeyPress,
    }
  },
  mounted() {
    this.favServicesStore.fetchFavouriteServices(this.notification)
  },
})
</script>

<template>
  <Inputter class="inputter"
            placeholder="Favourite services"
            hoverPlaceholder="Enter service or method"
            v-model="searchQuery">

  </Inputter>
  <n-tree
          ref="tree"
          :show-line="true"
          block-line
          :data="favServicesStore.treeData"
          :node-props="nodeProps"
          :pattern="searchQuery"
          :show-irrelevant-nodes="false"
          :default-expanded-keys="['Favourite services']"
          :override-default-node-click-behavior="override"
  />
</template>

<style>
</style>