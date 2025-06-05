<script lang="ts">
import {defineComponent, onUnmounted, ref, shallowRef} from 'vue'
import useConfig from "../../hooks/useConfig";
import * as monacoEditor from "monaco-editor";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useResponseStore} from "@/store/response";
import {useDebounceFn} from "@vueuse/core"
import {useNotification} from "naive-ui";
import {BrowserOpenURL} from "../../../wailsjs/runtime";

export type Monaco = typeof monacoEditor;

/**
 * Recursively traverses any JS object/array/string
 * and decodes \uXXXX sequences in strings in place.
 */
function decodeUnicodeInObject(data: any): void {
  if (Array.isArray(data)) {
    // Decode each element recursively
    data.forEach((item, idx) => {
      if (typeof item === 'string') {
        data[idx] = unescapeUnicodeSequences(item)
      } else {
        decodeUnicodeInObject(item)
      }
    })
  } else if (typeof data === 'object' && data !== null) {
    // Decode each field
    for (const key in data) {
      const val = data[key]
      if (typeof val === 'string') {
        data[key] = unescapeUnicodeSequences(val)
      } else {
        decodeUnicodeInObject(val)
      }
    }
  }
}

/**
 * Takes a string with \uXXXX sequences and
 * replaces each with the corresponding UTF-16 character.
 */
function unescapeUnicodeSequences(str: string): string {
  return str.replace(/\\u([\dA-Fa-f]{4})/g, (_, code) => {
    return String.fromCharCode(parseInt(code, 16))
  })
}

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
    const favStore = useFavouriteServiceStore()
    const responseStore = useResponseStore()
    const notification = useNotification()
    const isEditorDisabled = ref(false)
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
      readOnly: !props.isRequestEditor,
      wordWrap: "on", // Enable soft wrapping
      wordWrapColumn: 0, // Wrap text at the container's edge
      wordWrapMinified: true, // Wrap text even if the file is minified
      wrappingIndent: "same", // Align wrapped lines with the first line
      fixedOverflowWidgets: true, // Enable fixed position for widgets
    }

    const handleMount = (editor: monacoEditor.editor.IStandaloneCodeEditor, monaco: Monaco) => {
      monaco.languages.setLanguageConfiguration('json', {
        comments: {
          lineComment: '//'
        }
      })

      editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter, () => {
        if (!(favStore.getSelectedEnv == null || favStore.selectedNodeInfo.methodName == '')) {
          const url = favStore.getUrl
          if (url) {
            responseStore.fetchResponse(url, favStore.selectedNodeInfo, notification)
            favStore.fetchHistory(notification)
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
        comments: "ignore"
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

      if (!props.isRequestEditor) {
        // Register a custom command for the response editor's context menu.
        editor.addAction({
          id: 'format-json',
          label: 'Decode unicode escape sequences in JSON',
          contextMenuGroupId: 'navigation',
          contextMenuOrder: 0,
          run: (ed) => {
            // 1. Get the current text in the editor
            let currentValue = ed.getValue()

            // 2. Attempt to parse as JSON (if the response is valid JSON)
            try {
              let jsonData = JSON.parse(currentValue)

              // 3. Decode all \uXXXX sequences (recursively) within the object
              decodeUnicodeInObject(jsonData)

              // 4. Re-stringify the object, nicely formatted
              const newValue = JSON.stringify(jsonData, null, 2)

              // 5. Replace any leftover \uXXXX that JSON.stringify might keep
              //    (depending on characters). Optional, if you need *every*
              //    non-ASCII char fully unescaped in the final text.
              const fullyUnescaped = unescapeUnicodeSequences(newValue)

              // 6. Place the result back into the editor
              responseStore.setJsonSchema(fullyUnescaped)
            } catch (e) {
              console.error('Decoding failed:', e)
            }
          }
        });

        return;
      }

      const model = editor.getModel();
      if (model) {
        monaco.editor.onDidChangeMarkers(() => {
          const allMarkers = monaco.editor.getModelMarkers({resource: model.uri});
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

      const jsonKeyMatch = /"([^"]+)"\s*:/

      editor.onDidChangeCursorPosition((event) => {
        const position = event.position;
        const model = editor.getModel();

        if (!model) {
          return;
        }
        const textBeforeCursor = model.getValueInRange({
          startLineNumber: position.lineNumber,
          startColumn: 1,
          endLineNumber: position.lineNumber,
          endColumn: position.column,
        });

        console.log('text before cursor', textBeforeCursor)

        // Determine the key being edited (check if it's in the map)
        const keyMatch = jsonKeyMatch.exec(textBeforeCursor.trim());
        console.log('keymatch', keyMatch)
        if (keyMatch) {
          const key = keyMatch[1];
          const values = favStore.selectedNodeInfo.fieldsInfo[key].suggestValues;

          if (!values) {
            return
          }
        }

        // Get the line content at the cursor position
        const lineContent = model.getLineContent(position.lineNumber);

        // Extract the character before and after the cursor
        const charBefore = lineContent[position.column - 2] || '';
        const charAfter = lineContent[position.column - 1] || '';

        // Check if the cursor is inside ""
        if (charBefore === '"' && charAfter === '"') {
          console.log('Cursor is between quotes');
          // Trigger the suggestion menu
          setTimeout(() => {
            editor.trigger('keyboard', 'editor.action.triggerSuggest', {});
          }, 0); // Use a timeout to ensure it's invoked after the cursor change is processed
        }
      });

      monaco.languages.registerCompletionItemProvider("json", {
        provideCompletionItems: (model, position) => {
          // Get the word at the current position
          const wordInfo = model.getWordUntilPosition(position);

          // Ensure the range aligns with the word boundaries or cursor position
          const range = new monaco.Range(
              position.lineNumber,
              wordInfo.startColumn || position.column,
              position.lineNumber,
              wordInfo.endColumn || position.column
          );

          console.log("Cursor Position:", position);
          console.log("Word Info:", wordInfo);
          console.log("Range:", range);

          let key: string | null = null;
          for (let line = position.lineNumber; line > 0; line--) {
            // Get the text of the current line
            const lineContent = model.getLineContent(line);

            // Check if this line contains a key
            const keyMatch = jsonKeyMatch.exec(lineContent.trim());
            if (keyMatch) {
              key = keyMatch[1];
              break; // Stop searching once a key is found
            }
          }

          if (key) {
            const suggests = favStore.selectedNodeInfo.fieldsInfo[key]?.suggestValues;
            if (suggests) {
              console.log('sugests', suggests)
              return {
                suggestions: suggests.map((suggest: { description: string, value: string }) => ({
                  label: String(suggest.value),
                  kind: monaco.languages.CompletionItemKind.Value,
                  insertText: String(suggest.value),
                  documentation: suggest.description,
                  range, // Apply the valid range
                })),
              };
            }
          }

          return {suggestions: []};
        },
      });

      unsub = favStore.$onAction(({name, after}) => {
        if (name === "setSelectedNodeInfo" || name === "syncJSONForMethod") {
          after(() => {
            useDebounceFn(() => {
              editor.trigger('anyString', 'editor.action.formatDocument', null);
            }, 700)()
          });
        }
      });
    }

    const debouncedUpdateEditorValue = useDebounceFn((newValue: string) => {
      console.log('debounced', newValue)
      favStore.setSelectedJsonSchema(newValue, notification)
    }, 1000)

    onUnmounted(() => {
      if (typeof unsub === "function") {
        unsub();
      }
    });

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
      this.favStore.selectedNodeInfo.jsonSchema = newValue
      this.debouncedUpdateEditorValue(newValue)
    }
  }
})
</script>

<template>
  <div class="monaco-wrap"
       :class="favStore.selectedNodeInfo.methodName!='' ? 'enabled' : ''">
    <vue-monaco-editor @mount="handleMount"
                       v-model:value="editorValue"
                       @update:value="updateEditorValue"
                       theme="themeOverride"
                       :options="MONACO_EDITOR_OPTIONS"
                       language="json"/>
  </div>
</template>

<style>
.monaco-wrap {
  pointer-events: none;
  height: 83vh;
  width: 100%;
  position: relative;
}

.monaco-wrap.enabled {
  pointer-events: auto;
}

.monaco-editor-overlaymessage {
  display: none !important;
}
</style>