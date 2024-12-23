<script lang="ts">
import {defineComponent, ref, shallowRef} from 'vue'
import useConfig from "../hooks/useConfig";
import * as monacoEditor from "monaco-editor";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import { useDebounceFn } from "@vueuse/core"
import {useNotification} from "naive-ui";
import {BrowserOpenURL} from "../../wailsjs/runtime";
import {models} from "../../wailsjs/go/models";

export type Monaco = typeof monacoEditor;

export default defineComponent({
  props: {
    isRequestEditor: {
      type: Boolean,
      default: true
    },
  },
  name: 'MonacoEditor',
  setup(props) {
    const {theme, changeTheme} = useConfig()
    const editorReqRef = shallowRef()
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const notification = useNotification()
    const isEditorDisabled = ref(false)
    const MONACO_EDITOR_OPTIONS = {
      fontFamily: 'Mono, monospace',
      fontSize: 12,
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
      readOnly: !props.isRequestEditor,
      wordWrap: "on", // Enable soft wrapping
      wordWrapColumn: 0, // Wrap text at the container's edge
      wordWrapMinified: true, // Wrap text even if the file is minified
      wrappingIndent: "same", // Align wrapped lines with the first line
    }

    const handleMount = (editor: monacoEditor.editor.IStandaloneCodeEditor, monaco: Monaco) => {
      monaco.languages.setLanguageConfiguration('json', {
        comments:  {
          lineComment: '//'
        }
      })

      editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter, () => {
        if (!(favStore.getSelectedEnv == null || favStore.selectedNodeInfo.methodName == '')) {
          const url = favStore.getUrl
          if (url) {
            responseStore.fetchResponse(url, favStore.selectedNodeInfo.jsonSchema,
                favStore.selectedNodeInfo.headers as models.Header[], notification)
          }
        }
      });

      monaco.editor.addKeybindingRules([
        {
          keybinding: monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyW,
          command: "editor.action.smartSelect.expand",
        },
      ]);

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

      editorReqRef.value = editor

      if (!props.isRequestEditor) {
        return
      }

      const model = editor.getModel();
      if (model) {
        monaco.editor.onDidChangeMarkers(() => {
          const allMarkers = monaco.editor.getModelMarkers({ resource: model.uri });
          favStore.setIsValidationSchemeErr(allMarkers.filter(marker => marker.severity === monaco.MarkerSeverity.Error).length > 0);
        });
      }

      monaco.editor.registerLinkOpener({
        open: (link: any) => {
          console.log(link)
          BrowserOpenURL(link.toString())
          return true;
        },
      });
    }

    const debouncedUpdateEditorValue = useDebounceFn((newValue: string) => {
      console.log('debounced', newValue)
      favStore.setSelectedJsonSchema(newValue, notification)
    }, 500)

    return {
      theme,
      changeTheme,
      favStore,
      responseStore,
      handleMount,
      MONACO_EDITOR_OPTIONS,
      debouncedUpdateEditorValue,
      notification,
      ...props
    }
  },
  computed: {
    editorValue: {
      get() {
        console.log('im monaco with request editor', this.isRequestEditor)
        return this.isRequestEditor
            ? this.favStore.selectedNodeInfo.jsonSchema
            : this.responseStore.response?.JsonSchema;
      },
      set(newValue: string) {
        if (this.isRequestEditor) {
          console.log('computed set called', this.isRequestEditor)
          this.debouncedUpdateEditorValue(newValue)
        }
      }
    },
  },
  methods: {
    updateEditorValue(newValue: string) {
      this.debouncedUpdateEditorValue(newValue)
    }
  }
})
</script>

<template>
  <div class="monaco-wrap"
       :class="favStore.selectedNodeInfo.methodName!='' ? 'enabled' : ''"
  >
    <vue-monaco-editor
        @mount="handleMount"
        v-model:value="editorValue"
        @update:value="updateEditorValue"
        theme="themeOverride"
        :options="MONACO_EDITOR_OPTIONS" language="json"/>
  </div>
</template>

<style>
.monaco-wrap {
  pointer-events: none;
  height: 90vh;
  width: 100%;
  position: relative;
}
.monaco-wrap.enabled {
  pointer-events: auto;
  height: 90vh;
  width: 100%;
  position: relative;
}
.monaco-editor-overlaymessage { display: none !important; }
</style>