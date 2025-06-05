<script lang="ts">
import useConfig from "@/hooks/useConfig";
import {useServicesStore} from "@/store/services";
import type {CollapseProps} from 'naive-ui'
import {useNotification} from "naive-ui";
import {StarEmphasis20Regular} from '@vicons/fluent'
import Inputter from "@/components/http/Inputter.vue";
import {nextTick, ref} from "vue";

export default {
  name: 'ServiceLister',
  components: {Inputter, StarEmphasis20Regular},
  setup() {
    // config
    const {theme, changeTheme} = useConfig()
    const serviceStore = useServicesStore()
    const notification = useNotification()
    const searchQuery = ref('')

    return {
      theme,
      changeTheme,
      searchQuery,
      serviceStore,
      notification,
    };
  },
  computed: {
    filteredServices() {
      const query = this.searchQuery.toLowerCase();
      return Object.entries(this.serviceStore.serviceList)
          .filter(([key]) => key.toLowerCase().includes(query))
          .map(([name, isFavourite]) => ({ name, isFavourite }))
          .sort((a, b) => {
            const aExact = a.name.toLowerCase() === query ? 0 : 1;
            const bExact = b.name.toLowerCase() === query ? 0 : 1;
            return aExact - bExact; // Exact matches come first
          })
          .slice(0, 20);
    }
  },
  methods: {
    handleClick(service: { name: string, isFavourite: boolean }) {
      this.serviceStore.setSelectedService(service, this.notification)
    }
  },
  mounted() {
    this.serviceStore.fetchServiceList(this.notification);
  }
};
</script>

<template>
  <div class="collapse-wrap">
    <n-collapse class="collapse">
      <n-collapse-item title="Search services in PAAS"
                       name="1">
          <Inputter class="inputter"
                    placeholder="Search 🔎"
                    hoverPlaceholder="Enter service name"
                    v-model="searchQuery"
                    :round="false"></Inputter>
          <n-scrollbar style="max-height: 35vh;
              border-bottom-left-radius: 15px;
              border-bottom-right-radius: 15px;">
            <n-list class="list"
                    hoverable
                    clickable>
              <n-list-item class="list-item"
                           v-for="service in filteredServices"
                           :key="service.name"
                           @click="handleClick(service)">
                <NFlex justify="space-between">
                  <div>
                    {{ service.name }}
                  </div>
                  <n-icon class="star-icon"
                          :class="{ 'active': service.isFavourite }"
                          size="20"
                          icon-color="#0e7a0d">
                    <StarEmphasis20Regular/>
                  </n-icon>
                </NFlex>
              </n-list-item>
            </n-list>
          </n-scrollbar>
      </n-collapse-item>
    </n-collapse>
  </div>
</template>

<style scoped>
.star-icon.active {
  color: #73DC8C;
}

.inputter {
  background-color:#2C2827;
  border-top-left-radius: 15px;
  border-top-right-radius: 15px;
}

.list {
  background-color: #2C2827;
  border-bottom-left-radius: 15px;
  border-bottom-right-radius: 15px;
}

.collapse-wrap {
  margin-bottom: 20px;
}

</style>