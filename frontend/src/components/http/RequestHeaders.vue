<script lang="ts">
import {defineComponent} from 'vue'
import useConfig from "../../hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {models} from "../../../wailsjs/go/models";
import {TrashCan} from '@vicons/carbon'
import {useNotification} from "naive-ui";
import Test from "@/assets/patch_notes.md";
import Header = models.Header;

export default defineComponent({
  components: {Test, TrashCan},
  name: 'RequestHeaders',
  setup() {
    const {theme, changeTheme} = useConfig()
    const favStore = useFavouriteServiceStore()
    const notification = useNotification()
    const updateHeader = (index: number, field: keyof Header, value: string) => {
      console.log('called update HEader', index, field, value)
      favStore.updateHeader(index, field, value, notification);
    };

    const handleDelete = (index: number) => {
      favStore.deleteHeader(index, notification);
    };

    const handleAdd = () => {
      favStore.addHeader();
    };

    return {
      handleAdd,
      handleDelete,
      updateHeader,
      theme,
      changeTheme,
      favStore
    }
  },
})
</script>

<template>
  <n-scrollbar class="patch-notes-scroll">
    <n-flex v-for="(header, index) in favStore.selectedNodeInfo.headers"
            :key="index"
            class="header-wrap"
            justify="start"
            :wrap="false"
            align="center"
            :size="1">
      <n-input round
               placeholder="Name"
               :value="header.name"
               :key="'name-' + index"
               @update:value="(newValue: any) => updateHeader(index, 'name', newValue)"></n-input>
      <n-input round
               placeholder="Value"
               :value="header.value"
               :key="'value-' + index"
               @update:value="(newValue: any) => updateHeader(index, 'value', newValue)"></n-input>
      <n-button text
                style="font-size: 24px; margin-left: 5px"
                @click="handleDelete(index)">
        <n-icon>
          <TrashCan/>
        </n-icon>
      </n-button>
    </n-flex>
    <n-flex justify="center">
      <n-button class="addButton"
                round
                @click="handleAdd">
        +
      </n-button>
    </n-flex>
  </n-scrollbar>
</template>

<style>
.addButton {
  margin-top: 15px;
  width: 90%;
  background-color: #231F1F;
  color: #404043;
}

.header-wrap {
  padding: 10px;
}
</style>