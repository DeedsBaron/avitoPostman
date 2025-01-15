<script lang="ts">
import RequestResponse from "../components/RequestResponse.vue";
import FavouriteServicesTree from "@/components/FavouriteServicesTree.vue";
import ServicesLister from "@/components/ServicesLister.vue";
import useConfig from "@/hooks/useConfig";
import { onMounted, ref } from "vue";
import { marked } from "marked";

export default {
  name: 'PatchNotes',
  components: { RequestResponse, FavouriteServicesTree, ServicesLister },

  setup() {
    const { theme, changeTheme } = useConfig();
    const markdownContent = ref("");
    const test = ref("");

    const handleFileChange = async (event: Event) => {
      const fileInput = event.target as HTMLInputElement;
      const file = fileInput?.files?.[0];

      if (file) {
        const reader = new FileReader();
        reader.onload = async () => {
          const content = reader.result as string;
          markdownContent.value = content;

          // Use async/await to handle the promise returned by marked
          try {
            test.value = await marked(content);
          } catch (error) {
            console.error("Error processing markdown:", error);
          }
        };

        reader.readAsText(file);
      }
    };

    return {
      test,
      theme,
      changeTheme,
      markdownContent,
      handleFileChange,
    };
  },
}
</script>

<template>
  <div id="article" class="article page">
    <input type="file" @change="handleFileChange" />
    <div v-html="test"></div> <!-- Render the processed markdown as HTML -->
  </div>
</template>

<style>
</style>
