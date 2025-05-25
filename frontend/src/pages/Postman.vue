<script lang="ts">
import RequestResponse from "../components/http/RequestResponse.vue";
import FavouriteServicesTree from "@/components/http/FavouriteServicesTree.vue";
import ServicesLister from "@/components/http/ServicesLister.vue";
import useConfig from "@/hooks/useConfig";
import History from "@/components/http/History.vue";

export default {
  name: 'Postman',
  components: {History, RequestResponse, FavouriteServicesTree, ServicesLister},

  setup() {
    const {theme, changeTheme} = useConfig()

    return {
      theme,
      changeTheme,
    };
  },
}
</script>

<template>
  <n-split direction="horizontal"
           style="height: 100%"
           :max="0.75"
           :min="0.25"
           :default-size="0.25"
  >
    <template #1>
      <div class="left-scrollbar-container-wrap">
        <n-scrollbar style="height: 99vh;"
                     content-style="padding: 15px">
          <ServicesLister></ServicesLister>
          <History></History>
          <FavouriteServicesTree></FavouriteServicesTree>
        </n-scrollbar>
      </div>
    </template>
    <template #2>
      <n-layout-content class="content"
                        content-style="padding: 10px 24px 0px 24px; overflow: hidden;"
                        :native-scrollbar="true">
        <n-flex vertical
                justify="space-around"
                :size="10">
          <RequestResponse class="rr"></RequestResponse>
        </n-flex>
      </n-layout-content>
    </template>
  </n-split>

</template>

<style>
.left-scrollbar-container-wrap {
  background-color: #231F1F;
  height: 100vh;
  box-sizing: border-box;
}
</style>