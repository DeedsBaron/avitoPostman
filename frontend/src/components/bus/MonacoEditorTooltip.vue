<script lang="ts">
import {defineComponent, onUnmounted, ref, watch} from 'vue'
import useConfig from "../../hooks/useConfig";
import * as monacoEditor from "monaco-editor";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import {useNotification} from "naive-ui";
import {BrowserOpenURL} from "../../../wailsjs/runtime";


export type Monaco = typeof monacoEditor;

export default defineComponent({
  name: 'MonacoEditorTooltip',
  props: {
    monacoId: {
      type: String,
      default: ''
    },
    editorValue: {
      default: ''
    },
    color: {
      default: ''
    },
    canEdit: {
      type: Boolean,
      default: true
    }
  },
  emits: ['update:editorValue'],
  setup(props, context) {
    const emit = context.emit
    const {theme, changeTheme} = useConfig()
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const notification = useNotification()
    const themeName = ref('')
    let unsub: (() => void) | undefined;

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
      scrollBeyondLastLine: false,
      readOnly: false,
      wordWrap: "on", // Enable soft wrapping
      wordWrapColumn: 0, // Wrap text at the container's edge
      wordWrapMinified: true, // Wrap text even if the file is minified
      wrappingIndent: "same", // Align wrapped lines with the first line
      fixedOverflowWidgets: true, // Enable fixed position for widgets
      glyphMargin: false,
      lineNumbersMinChars: 3,
    }

    const handleMount = (editor: monacoEditor.editor.IStandaloneCodeEditor, monaco: Monaco) => {
      monaco.languages.setLanguageConfiguration('json', {
        comments: {
          lineComment: '//'
        }
      })

      monaco.editor.addKeybindingRules([
        {
          keybinding: monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyW,
          command: "editor.action.smartSelect.expand",
        },
      ]);

      monaco.languages.json.jsonDefaults.setDiagnosticsOptions({
        comments: "ignore"
      });

      const themeNaming = `theme${props.monacoId}`
      monaco.editor.defineTheme(themeNaming, {
        base:  'vs-dark',
        inherit: true,
        rules: [],
        colors: {
          'editor.background': props.color
        }
      })

      themeName.value = themeNaming
      console.log('im monaco', props.monacoId, 'my theme is', themeName.value)

      // make indepent buffer
      const uri = monaco.Uri.parse(`inmemory://model/${props.monacoId}.json`)
      let model = monaco.editor.getModel(uri)
      if (!model) {
        model = monaco.editor.createModel(
            props.editorValue,
            'json',
            uri
        )
      }
      editor.setModel(model)

      monaco.editor.registerLinkOpener({
        open: (link: any) => {
          console.log(link)
          BrowserOpenURL(link.toString())
          return true;
        },
      });

      const container = document.getElementById(props.monacoId);

      const updateHeight = () => {
        const contentHeight = Math.min(1000, editor.getContentHeight());
        if (container != null) {
          container.style.width = `100%`;
          container.style.height = `${contentHeight}px`;
          editor.layout({ width: container.clientWidth, height: contentHeight });
        }
      };

      const doFormatAndResize = async () => {
        await editor.getAction('editor.action.formatDocument')?.run();
        if (!props.canEdit) {
          editor.updateOptions({readOnly: true});
        }
        updateHeight();
      }

      editor.onDidChangeModelContent(() => {
        const newValue = editor.getValue()
        emit('update:editorValue', newValue)
      })

      doFormatAndResize();
      editor.setValue(props.editorValue)

      watch(
          () => props.editorValue,
          async (newVal) => {
            if (editor.getValue() !== newVal) {
              console.log('monaco watcher', props.monacoId, props.editorValue, newVal)
              if (!props.canEdit) {
                editor.updateOptions({readOnly: false});
              }

              editor.setValue(newVal)
              await editor.getAction('editor.action.formatDocument')?.run();
              updateHeight();

              if (!props.canEdit) {
                editor.updateOptions({readOnly: true});
              }
            }
          }
      )
    }

    onUnmounted(() => {
      if (typeof unsub === "function") {
        unsub();
      }
    });

    return {
      theme,
      changeTheme,
      themeName,
      favStore,
      responseStore,
      handleMount,
      MONACO_EDITOR_OPTIONS,
      notification,
      ...props
    }
  },
})
</script>

<template>
  <vue-monaco-editor
      :id="monacoId"
      class="monaco-editor-tooltip"
      @mount="handleMount"
      :theme="themeName"
      :options="MONACO_EDITOR_OPTIONS"
      language="json"/>
</template>

<style>

.monaco-editor-overlaymessage {
  display: none !important;
}
</style>