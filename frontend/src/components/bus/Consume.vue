<script lang="ts">
import {defineComponent} from 'vue'
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import {TrashCan} from '@vicons/carbon'
import {useNotification} from "naive-ui";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";
import Inputter from "@/components/http/Inputter.vue";

export default defineComponent({
  props: {
    busType: {
      type: String,
      default: '',
    }
  },
  components: {Inputter, MonacoEditorTooltip, TrashCan},
  name: 'Consume',
  setup(props) {
    const favDatabusStore = useFavouriteDatabusStore()
    const notification = useNotification()

    return {
      notification,
      favDatabusStore,
      props,
    }
  },
})
</script>

<template>
  <div class="consume-wrap">

  </div>
</template>

<style>

.consume-wrap {
  height: 100vh;
  background-color: #231F1F;
}

</style>