<script lang="ts">
import useConfig from "../hooks/useConfig"
import EnvChooser from "../components/EnvChooser.vue";
import Inputter from "../components/Inputter.vue";
import RequestResponse from "../components/RequestResponse.vue";
import FavouriteServicesTree from "@/components/FavouriteServicesTree.vue";
import ServicesLister from "@/components/ServicesLister.vue";
import { CashOutline as CashIcon } from '@vicons/ionicons5'
import {CollapseProps, useNotification} from "naive-ui";
import {useServicesStore} from "@/store/services";

export default {
  name: 'Postman',
  components: {
    FavouriteServicesTree,
    RequestResponse, Inputter, EnvChooser,
    ServicesLister, CashIcon,},

  setup() {
    const {theme, changeTheme} = useConfig()
    const notification = useNotification()
    const serviceStore = useServicesStore()
    const handleItemHeaderClick: CollapseProps['onItemHeaderClick'] = ({
       expanded
     }) => {
      serviceStore.setIsExpanded(expanded)
    }
    return {
      theme,
      changeTheme,
      notification,
      handleItemHeaderClick
    };
  },
  methods: {
    onEscPress(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        console.log('esc pressed')
        this.notification.destroyAll()
      }
    },

  },
  mounted() {
    window.addEventListener('keydown', this.onEscPress);
  }
}
</script>

<template>
    <n-layout
        class="layout"
        has-sider
        :native-scrollbar="false"
    >
      <n-layout-sider
          :show-collapsed-content=false
          collapse-mode="width"
          :collapsed-width="0"
          :width="300"
          show-trigger="bar"
          content-style="padding: 24px;"
      >
          <n-collapse class="collapse"
                      @item-header-click="handleItemHeaderClick"
          >
            <n-collapse-item title="Search services in PAAS" name="1">
              <div>
                <ServicesLister class="service-lister">
                </ServicesLister>
              </div>
            </n-collapse-item>
            <div class="tree-wrap">
              <FavouriteServicesTree>
              </FavouriteServicesTree>
            </div>
          </n-collapse>
      </n-layout-sider>
      <n-layout-content
          content-style="padding: 24px;">
        <n-flex vertical justify="space-around" :size="10">
          <RequestResponse class="rr"></RequestResponse>
        </n-flex>
      </n-layout-content>
    </n-layout>
</template>

<style scoped>
.tree-wrap {
  margin-top: 20px;
}

.collapse {
  margin-bottom: 20px;
}

.rr{
  max-height: 100vh;
}
</style>
