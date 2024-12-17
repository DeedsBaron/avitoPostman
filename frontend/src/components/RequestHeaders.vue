<script lang="ts">
import {defineComponent} from 'vue'
import useConfig from "../hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {models} from "../../wailsjs/go/models";
import Header = models.Header;
import {TrashCan} from '@vicons/carbon'

export default defineComponent({
  components: {TrashCan},
  name: 'RequestHeaders',
  setup() {
    const {theme, changeTheme} = useConfig()
    const favStore = useFavouriteServiceStore()
    const updateHeader = (index: number, field: keyof Header , value: string) => {
      console.log('called update HEader', index, field, value)
      favStore.updateHeader(index, field, value);
      checkAndDeleteHeader(index);
    };
    const checkAndDeleteHeader = (index: number) => {
      // const header = favStore.selectedHeaders[index];
      // if (header.name.trim() === '' && header.value.trim() === '' && favStore.selectedHeaders.length > 1) {
      //   favStore.deleteHeader(index);
      // }
    };

    const handleDelete = (index: number) => {
      favStore.deleteHeader(index);
    };

    const handleAdd = () => {
      favStore.addHeader();
    };

    return {
      handleAdd,
      handleDelete,
      checkAndDeleteHeader,
      updateHeader,
      theme,
      changeTheme,
      favStore
    }
  },
})
</script>

<template>
  <n-flex
      v-for="(header, index) in favStore.selectedNodeInfo.headers" :key="header.name"
      class="header-wrap"
      justify="start"
      :wrap="false"
      align="center"
      :size="1"
  >
    <n-input round
             placeholder="Name"
             :value="header.name"
             @update:value="(newName: any) => updateHeader(index, 'name', newName)"
    >
    </n-input>
    <n-input round
             :value="header.value"
             @update:value="(newValue: any) => updateHeader(index, 'value', newValue)"
    >
    </n-input>
    <n-button text
              style="font-size: 24px; margin-left: 5px"
              @click="handleDelete(index)"
    >
      <n-icon>
        <TrashCan />
      </n-icon>
    </n-button>
  </n-flex>
  <n-flex justify="center">
    <n-button
        class="addButton"
        round
        @click="handleAdd"
    >
      +
    </n-button>
  </n-flex>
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