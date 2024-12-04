<script lang="ts">
import {ResizableHandle, ResizablePanel, ResizablePanelGroup} from '@/components/ui/resizable'
import {defineComponent, ref, shallowRef, watch} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import * as monacoEditor from 'monaco-editor/esm/vs/editor/editor.api';
import EnvChooser from "@/components/EnvChooser.vue";
import Inputter from "@/components/Inputter.vue";
import {useEnvStore} from "@/store/env";
import {useNotification} from "naive-ui";
export type Monaco = typeof monacoEditor;

export default defineComponent({
  components: {Inputter, EnvChooser, ResizablePanelGroup, ResizablePanel, ResizableHandle},
  name: 'RequestResponse',
  setup() {
    const envStore = useEnvStore()
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const {theme, changeTheme} = useConfig()
    const editorRef = shallowRef()
    const resizerSelected = ref(false)
    const urlQuery = ref('')
    const notification = useNotification()
    const MONACO_EDITOR_OPTIONS = {
      fontFamily: 'Mono, monospace', // Set desired font
      fontSize: 12, // Set font size
      automaticLayout: true,
      formatOnType: true,
      formatOnPaste: true,
      minimap: {enabled: false},
      scrollbar: {
        vertical: "hidden",
        horizontal: "hidden",
        alwaysConsumeMouseWheel: false,
        verticalScrollbarSize: 0
      },
      scrollBeyondLastLine:false,
    }

    const handleMount = (editor: monacoEditor.editor.IStandaloneCodeEditor, monaco: Monaco) => {
      monaco.languages.setLanguageConfiguration('json', {
        comments:  {
          lineComment: '//'
        }
      })

      monaco.languages.json.jsonDefaults.setDiagnosticsOptions({
        comments:"ignore"
      });

      monaco.editor.defineTheme('themeOverride', {
        base: 'vs-dark',
        inherit: true,
        rules: [],
        colors: {
          'editor.background': '#231F1F',
        }
      });

      monaco.editor.setTheme('themeOverride');

      editorRef.value = editor
    }

    function formatCode() {
      editorRef.value?.getAction('editor.action.formatDocument').run()
    }

    function updateUrlQuery() {
      if (envStore.getSelectedEnv) {
        urlQuery.value = envStore.getSelectedEnv.url +
            "service-" +
            favStore.selectedService + '/' +
            favStore.selectedMethodName + '/'
      }
    }

    envStore.$subscribe(() => {
      updateUrlQuery()
    })

    favStore.$subscribe(() => {
      updateUrlQuery()
    })

    return {
      theme,
      changeTheme,
      handleMount,
      formatCode,
      MONACO_EDITOR_OPTIONS,
      favStore,
      resizerSelected,
      envStore,
      urlQuery,
      responseStore,
      notification,
    }
  },
  methods: {
    handleClick() {
      this.responseStore.fetchResponse(this.urlQuery, this.favStore.selectedJsonSchema, this.notification)
    }
  },
  mounted() {
    const targetNode = document.querySelector('[role="separator"]');

    if (targetNode) {
      // Create a mutation observer callback function
      const mutationCallback = (mutationsList: any) => {
        mutationsList.forEach((mutation: any) => {
          if (mutation.type === 'attributes' && mutation.attributeName === 'data-state') {
            const newState = targetNode.getAttribute('data-state');
            this.resizerSelected = newState === 'hover' || newState === 'drag';
          }
        });
      };

      const observer = new MutationObserver(mutationCallback);

      // Configure the observer to watch for attribute changes
      const config = { attributes: true };

      // Start observing the target node
      observer.observe(targetNode, config);
    } else {
      console.error('No element with role="separator" found.');
    }
  },
})
</script>

<template>
  <n-flex justify="space-between"
          :wrap="false"
          align="center"
  >
    <EnvChooser>
    </EnvChooser>
    <Inputter
        class="inputter"
        placeholder="URL"
        hoverPlaceholder="Enter URL or select method from favourites"
        v-model="urlQuery"
    ></Inputter>
    <n-button class="button"
              round size="large"
              @click="handleClick"
    >
      Send
    </n-button>
  </n-flex>
  <ResizablePanelGroup class="resize-group" direction="horizontal">
    <ResizablePanel class="request">
      <div class="monaco-wrap">
        <vue-monaco-editor
            v-model:value="favStore.selectedJsonSchema"
            theme="themeOverride"
            @mount="handleMount"
            :options="MONACO_EDITOR_OPTIONS" language="json"/>
      </div>
    </ResizablePanel>
    <ResizableHandle class="resizer"
    :class="{ 'resizer-selected': resizerSelected }">
    </ResizableHandle>
    <ResizablePanel class="response">
      <div class="monaco-wrap">
        <vue-monaco-editor
            v-model:value="responseStore.getJsonSchema"
            theme="themeOverride"
            @mount="handleMount"
            :options="MONACO_EDITOR_OPTIONS" language="json"/>
      </div>
    </ResizablePanel>
  </ResizablePanelGroup>
</template>

<style>
.monaco-wrap{
  width: 100%; /* Or a specific width */
  position: relative; /* Ensure it acts as a boundary */
  overflow: hidden; /* Prevent children from extending */
  border-right: 4px solid transparent; /* Default transparent border */
  transition: border-color 0.3s ease; /* Smooth transition for border color */
  height: 100vh;
}

.resizer.resizer-selected {
  background-color: #73DC8C;
  width: 2px;
}

.resize-group {
  background-color: #231F1F;
  border-radius: 15px;
  height: 100vh;
}

.resizer {
  width: 1px;
  background-color: #2D2929;
}

</style>