<script lang="ts">
import useConfig from "../../hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useNotification} from "naive-ui";
import dialogWrap from "@/helpers/dialog_wrap";

export default {
  props: {
    onClick: {
      type: Function,
      required: true,
    },
    serviceName: {
      type: String,
      default: '',
    },
  },
  name: 'TreeActionsButton',
  setup(props) {
    // config
    const {theme, changeTheme,} = useConfig()
    const favStore = useFavouriteServiceStore()
    const showDialog = dialogWrap()
    const notification = useNotification()

    return {
      theme,
      changeTheme,
      favStore,
      showDialog,
      notification,
      ...props,
    }
  },
  methods: {
    handleClick(e: MouseEvent) {
      e.stopPropagation();
      this.$props.onClick(e)
    },

    handleSelect(key: string | number) {
        if (this.serviceName !== '') {
          this.favStore.handleSelectedServiceAction(key as string, this.serviceName, this.showDialog, this.notification)
        }
    },
  },
}

</script>

<template>
  <n-dropdown
      trigger="click"
      :options=favStore.servicesActionList
      @select=handleSelect>
    <n-button
        text style="font-size: 24px"
        @click="handleClick">
        <slot />
    </n-button>
  </n-dropdown>
</template>

<style>
</style>