<script lang="ts">
import {onUnmounted, ref} from "vue";
import {splitByFirstOccurrence} from "@/helpers/utils.js"
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useNotification} from "naive-ui";
import {Reload} from "@vicons/ionicons5";
import {ArrowDropDownOutlined} from "@vicons/material";

import {SplitterGroup} from "radix-vue";
import {useDebounceFn} from "@vueuse/core";
import {METHOD_TYPE_COLOR_MAP, METHOD_TYPE_GET} from "@/constant/constant";

export default {
  name: "UrlInputter",
  components: {SplitterGroup, Reload, ArrowDropDownOutlined},
  props: {
    placeholder: {
      type: String,
      default: "URL",
    },
    hoverPlaceholder: {
      type: String,
      default: "Enter URL or select method from favourites",
    }
  },
  setup(props) {
    const editableDiv = ref<HTMLDivElement | null>(null);
    const focused = ref(false);
    const currentPlaceholder = ref(props.placeholder)
    const favStore = useFavouriteServiceStore();
    const notification= useNotification();
    const isEmpty = ref(favStore.getUrl?.length === 0);

    const tokensColors = {
      noToken: '#4B78E6',
      httpProtocol: '#73DC8C',
      httpsProtocol: '#FFA24E',
      afterProtocol: '#7D7D7D',
      domainColor: "#4B78E6",
      pathColor: "#8CB4CD",
    }

    const updateHTML = (needToRestoreCaret: boolean) => {
      if (!editableDiv.value) return;

      // Сохраняем позицию коректи, это нужно так как динамическое встраивание хтмл не умеет сохранять позицию каретки
      const selection = window.getSelection();
      const range = selection?.rangeCount as number > 0 ? selection?.getRangeAt(0) : null;
      const caretOffset = range
          ? getCaretPosition(editableDiv.value, range)
          : null;

      let highlightedHTML = "";

      const content = favStore.getUrl || "";
      
      const firstToken = content.includes("://") ? content.split("://")[0] : "";
      const secondToken = content.includes("://") ? "://" : "";
      const thirdToken = content.includes("://") ? content.split("://")[1].split("/")[0] : "";
      let fourthToken = ''
      let fifthToken = !content.includes("://") && !content.includes("/") ? content : "";
      if (content.includes("://")) {
        const [, afterProtocol] = splitByFirstOccurrence(content, "://")
        if (afterProtocol?.includes("/")) {
          const [, after] = splitByFirstOccurrence(afterProtocol, "/")
          fourthToken = '/' + after
        }
      } else if (content.includes("/")) {
        const [before, after] = splitByFirstOccurrence(content, "/")
        fourthToken = '/' + after
        fifthToken = before
      }

      // Debug output
      // console.log("Content:", content);
      // console.log("First Token:", firstToken);
      // console.log("Second Token:", secondToken);
      // console.log("Third Token:", thirdToken);
      // console.log("Fourth Token:", fourthToken);
      // console.log("Fifth Token:", fifthToken);

      function getProtocolColor(firstToken: any) {
        switch (firstToken) {
          case "http":
            return tokensColors.httpProtocol;
          case "https":
            return tokensColors.httpsProtocol;
          default:
            return tokensColors.noToken;
        }
      }

      // Assemble the HTML
      highlightedHTML += `<span style="color: ${getProtocolColor(firstToken)};">${firstToken}</span>`;
      highlightedHTML += `<span style="color: ${tokensColors.afterProtocol};">${secondToken}</span>`;
      highlightedHTML += `<span style="color: ${tokensColors.domainColor};">${thirdToken}</span>`;
      highlightedHTML += `<span style="color: ${tokensColors.noToken};">${fifthToken}</span>`;
      highlightedHTML += `<span style="color: ${tokensColors.pathColor};">${fourthToken}</span>`;

      // Апдейт хтмл
      editableDiv.value.innerHTML = highlightedHTML;
      // Ресторим позицию каретки
      if (caretOffset !== null && needToRestoreCaret) {
        restoreCaretPosition(editableDiv.value, caretOffset);
      }
    };

    const unsub = favStore.$onAction(({ name, after }) => {
      if (name === "setUrl") {
        after(() => {
          updateHTML(false);
          isEmpty.value = favStore.getUrl?.length === 0;
        });
        focused.value =false
      }
    });

    const getCaretPosition = (element: any, range: any) => {
      const preCaretRange = range.cloneRange();
      preCaretRange.selectNodeContents(element);
      preCaretRange.setEnd(range.endContainer, range.endOffset);
      return preCaretRange.toString().length;
    };

    const restoreCaretPosition = (element: any, offset: any) => {
      const range = document.createRange();
      const selection = window.getSelection();
      let currentNode = element;
      let currentOffset = 0;

      while (currentNode) {
        if (currentNode.nodeType === Node.TEXT_NODE) {
          const nextOffset = currentOffset + currentNode.length;
          if (offset <= nextOffset) {
            range.setStart(currentNode, offset - currentOffset);
            range.collapse(true);
            break;
          }
          currentOffset = nextOffset;
        }
        currentNode =
            currentNode.firstChild || currentNode.nextSibling || currentNode.parentNode.nextSibling;
      }

      selection?.removeAllRanges();
      selection?.addRange(range);
    };

    const editableStyles = {
      border: "1px solid #231F1F",
    };

    onUnmounted(() => {
      unsub()
    });

    return {
      editableDiv,
      focused,
      editableStyles,
      currentPlaceholder,
      isEmpty,
      favStore,
      updateHTML,
      ...props,
      notification
    };
  },
  methods: {
    handleMouseOver() {
      // console.log('mouse over', 'focused', this.focused, 'empty', this.isEmpty)
      if (this.focused || !this.isEmpty) {
          return
      }
      this.currentPlaceholder = this.hoverPlaceholder
      console.log(this.placeholder)
      this.editableStyles.border = "1px solid #73DC8C"
    },
    handleMouseOut() {
      // console.log('mouse out', 'focused', this.focused, 'empty', this.isEmpty)
      if (this.focused || !this.isEmpty) {
        return
      }
      this.currentPlaceholder=this.placeholder
      this.editableStyles.border = "1px solid #231F1F"
    },
    handleFocus() {
      const isInside = this.$el.contains(document.activeElement);
      if (isInside) return;

      console.log('mouse focus', 'focused', this.focused, 'empty', this.isEmpty)
      this.focused = true
      this.currentPlaceholder=''
      this.editableStyles.border = "1px solid #80E6C4"
    },
    handleBlur() {
      const isInside = this.$el.contains(document.activeElement);
      if (isInside) return;
      console.log('mouse blur', 'focused', this.focused, 'empty', this.isEmpty)
      if (!this.isEmpty) {
        return
      }
      this.focused = false
      this.currentPlaceholder=this.placeholder
      this.editableStyles.border = "1px solid #231F1F"
    },
    handleInput(event: any) {
      const text = event.target.textContent;
      this.$emit("update:value", text);
      this.isEmpty = text.length === 0;
      console.log('handle input', text)
      this.favStore.updateUrl(text);
      this.updateHTML(true);

      useDebounceFn(() => {
        console.log('updateFavouriteService debounced')
        this.favStore.updateFavouriteService(text,
            this.favStore.getSelectedEnv ? this.favStore.getSelectedEnv.key : '', this.notification)
      }, 1500)()
    },
    methodType() {
      if (this.favStore.selectedNodeInfo.methodType)
        return this.favStore.selectedNodeInfo.methodType
      return METHOD_TYPE_GET
    },
    handleSelect(key: string | number) {
      console.log('handle selecet method type key', key)
      if (key) {
        if (this.favStore.selectedNodeInfo.methodType !== key) {
          this.favStore.updateMethodType(key as string, this.notification)
        }
      }
    },
  },
  computed: {
    METHOD_TYPE_COLOR_MAP() {
      return METHOD_TYPE_COLOR_MAP
    },
    disabled() {
      console.log('computed disabled', !this.favStore.getSelectedEnv || this.favStore.selectedNodeInfo.methodName == '')
      return !this.favStore.getSelectedEnv || this.favStore.selectedNodeInfo.methodName == '';
    },
    isApico() {
      return this.favStore.selectedNodeInfo.isApico;
    }
  },
  mounted() {
    this.updateHTML(false)
  },
};
</script>

<template>
  <div class="urlInputterWrap"
       @mouseover="handleMouseOver"
       @mouseout="handleMouseOut"
       :class="disabled ? 'disabled' : ''">
    <n-dropdown
        class="method-dropdown"
        trigger="click"
        :options=favStore.methodTypes
        @select=handleSelect
        :show-arrow="true"
    >
      <div class="text-wrap-method"
           :class="!isApico ? 'disabled' : ''"
      >
        <div class="text-method-type">
          <n-flex
              :size=0
              align="center"
          >
            <span class="text-method-span"
                  :style="{color: disabled ? '' : METHOD_TYPE_COLOR_MAP[methodType()]}">
              {{methodType()}}
            </span>
            <NIcon :size=20
                   :color="disabled ? '' : METHOD_TYPE_COLOR_MAP[methodType()]">
              <ArrowDropDownOutlined/>
            </NIcon>
          </n-flex>
        </div>
      </div>
    </n-dropdown>
    <div
        :contenteditable="disabled ? 'false' : 'true'"
        class="urlInputter"
        :class="isEmpty ? 'empty' : ''"
        @input="(event: any) => handleInput(event)"
        :data-placeholder="currentPlaceholder"
        ref="editableDiv">
    </div>
    <n-tooltip trigger="hover">
      <template #trigger>
        <n-button
            class="reload-button"
            text
            style="font-size: 24px"
            @mousedown.prevent
            @click="favStore.setDefaultUrlQuery(notification)"
        >
          <n-icon>
            <Reload />
          </n-icon>
        </n-button>
      </template>
      Cгенерировать URL
    </n-tooltip>
  </div>
</template>

<style scoped>

.reload-button {
  --n-text-color-hover: #73DC8C !important;
  padding-left: 5px;
}

.urlInputterWrap.disabled{
  pointer-events: none;
  opacity: 0.5;
}

.urlInputterWrap:focus-within {
  box-shadow: 0 0 8px 0 rgba(99, 226, 183, 0.3);
  border: 1px solid #80E6C4;
  background-color: #2D2B2B;
}

.urlInputterWrap:hover:not(:focus-within) {
  border: 1px solid #73DC8C;
}

.urlInputterWrap {
  background-color: #231F1F;
  border-radius: 25px;
  overflow: hidden;
  display: inline-flex ;
  align-items: center;
  flex-grow: 1;
  position: relative;
  padding-left: 14px;
  padding-right: 14px;
  border: 1px solid #231F1F;
  width: 100%;
}

.urlInputter {
  padding: 0;
  height: 40px;
  line-height: 40px;
  width: 100%;
  caret-color: #63e2b7;
  border: none;
  outline: none;
  overflow: hidden;
  text-overflow: fade;
  white-space: nowrap;
  flex: 1;
}

.urlInputter.empty::before {
  content: attr(data-placeholder);
  color: #767474;
  pointer-events: none;
  user-select: none;
  position: absolute;
}

.text-wrap-method {
  user-select: none;
  cursor: pointer;
  border-radius: 10px;
  padding-left: 5px;
  margin-right: 5px;
}

.text-wrap-method:hover {
  background-color: #323030;
}

.text-method-type {
  margin: 1px 1px;
}

.text-method-span,
.method-dropdown {
  font-family: 'SansSerif', sans-serif;
}

.text-wrap-method.disabled {
  pointer-events: none;
  opacity: 0.5;
}

</style>

