<script lang="ts">
import useConfig from "../hooks/useConfig"
import EnvChooser from "../components/EnvChooser.vue";
import Inputter from "../components/Inputter.vue";
import RequestResponse from "../components/RequestResponse.vue";
import FavouriteServicesTree from "@/components/FavouriteServicesTree.vue";
import ServicesLister from "@/components/ServicesLister.vue";
import { CashOutline as CashIcon } from '@vicons/ionicons5'
import {useNotification} from "naive-ui";

export default {
  name: 'Postman',
  components: {
    FavouriteServicesTree,
    RequestResponse, Inputter, EnvChooser,
    ServicesLister, CashIcon,},

  setup() {
    const {theme, changeTheme} = useConfig()
    const notification = useNotification()

    return {
      theme,
      changeTheme,
      notification,
    };
  },
}
</script>

<template>
  <n-layout style="height: 100vh">
    <n-layout has-sider position="absolute">
      <n-layout-sider
          :show-collapsed-content=false
          collapse-mode="width"
          :collapsed-width="0"
          :width="340"
          show-trigger="bar"
          content-style="padding: 24px 0px 0px 24px"
          :native-scrollbar="false"
      >
        <ServicesLister></ServicesLister>
        <FavouriteServicesTree></FavouriteServicesTree>
      </n-layout-sider>
      <n-layout-content
          class="content"
          content-style="padding: 24px 24px 0px 24px; overflow: hidden"
          :native-scrollbar="true"
      >
        <n-flex vertical justify="space-around" :size="10">
          <RequestResponse class="rr"></RequestResponse>
        </n-flex>
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<style scoped>
</style>
