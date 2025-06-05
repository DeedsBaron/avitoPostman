<script lang="ts">
import useConfig from "@/hooks/useConfig";
import BusTopicLister from "@/components/bus/BusTopicLister.vue";
import BusTree from "@/components/bus/BusTree.vue";
import ProduceConsume from "@/components/bus/ProduceConsume.vue";
import {BUS_TYPE_DATABUS} from "@/constant/constant";

export default {
  name: 'Databus',
  components: {
    ProduceConsume, BusTree, BusTopicLister,
  },

  setup() {
    const {theme, changeTheme} = useConfig()

    return {
      theme,
      changeTheme,
      BUS_TYPE_DATABUS,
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
          <BusTopicLister :busType="BUS_TYPE_DATABUS"></BusTopicLister>
          <BusTree :busType="BUS_TYPE_DATABUS"></BusTree>
        </n-scrollbar>
      </div>
    </template>
    <template #2>
      <div class="produce-consume-wrap">
        <ProduceConsume :busType="BUS_TYPE_DATABUS"></ProduceConsume>
      </div>
    </template>
  </n-split>

</template>

<style>
.produce-consume-wrap {
  padding: 0 24px 0 24px;
}

.left-scrollbar-container-wrap {
  background-color: #231F1F;
  height: 100vh;
  box-sizing: border-box;
}
</style>