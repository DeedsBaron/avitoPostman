<script lang="ts">
import useConfig from "@/hooks/useConfig";
import Test from "../assets/patch_notes.md";
import ServicesLister from "@/components/ServicesLister.vue";
import FavouriteServicesTree from "@/components/FavouriteServicesTree.vue";
export default {
  name: 'PatchNotes',
  components: {FavouriteServicesTree, ServicesLister, Test},

  setup() {
    const { theme, changeTheme } = useConfig();

    return {
      theme,
      changeTheme,
      Test,
    };
  },
}
</script>

<template>
  <n-scrollbar style="height: 99vh;">
    <Test class="patch-notes"></Test>
  </n-scrollbar>
</template>

<style>
.patch-notes {
  margin-right: 24px;
  padding-left: 24px;
  margin-top: 14px;
  padding-top: 2px;
  padding-bottom: 24px;
  font-family: 'SansSerif', sans-serif;
  background-color: #231F1F;
  border-radius: 15px;
}
</style>
