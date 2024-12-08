<script>
import {onMounted, ref, watch} from "vue";
import {splitByFirstOccurrence} from "@/helpers/utils.ts"

export default {
  name: "UrlInputter",
  props: {
    modelValue: {
      type: String,
      required: true,
    },
    placeholder: {
      type: String,
      default: "URL",
    },
    hoverPlaceholder: {
      type: String,
      default: "Enter URL or select method from favourites",
    }
  },
  emits: ["update:modelValue"],
  setup(props, {emit}) {
    const editableDiv = ref(null);
    const focused = ref(false);
    const isEmpty = ref(true);
    const currentPlaceholder = ref(props.placeholder)
    const tokensColors = {
      noToken: '#4B78E6',
      httpProtocol: '#FFA24E',
      httpsProtocol: '#73DC8C',
      afterProtocol: '#7D7D7D',
      domainColor: "#4B78E6",
      pathColor: "#8CB4CD",
    }

    const updateHTML = () => {
      if (!editableDiv.value) return;

      // Сохраняем позицию коректи, это нужно так как динамическое встраивание хтмл не умеет сохранять позицию каретки
      const selection = window.getSelection();
      const range = selection.rangeCount > 0 ? selection.getRangeAt(0) : null;
      const caretOffset = range
          ? getCaretPosition(editableDiv.value, range)
          : null;

      let highlightedHTML = "";

      const content = props.modelValue;
      
      const firstToken = content.includes("://") ? content.split("://")[0] : "";
      const secondToken = content.includes("://") ? "://" : "";
      const thirdToken = content.includes("://") ? content.split("://")[1].split("/")[0] : "";
      let fourthToken = ''
      let fifthToken = !content.includes("://") && !content.includes("/") ? content : "";
      if (content.includes("://")) {
        const [, afterProtocol] = splitByFirstOccurrence(content, "://")
        if (afterProtocol.includes("/")) {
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

      function getProtocolColor(firstToken) {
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
      if (caretOffset !== null) {
        restoreCaretPosition(editableDiv.value, caretOffset);
      }
    };

    const handleInput = (event) => {
      const text = event.target.textContent;
      emit("update:modelValue", text);
      isEmpty.value = text.length === 0;
    };

    const getCaretPosition = (element, range) => {
      const preCaretRange = range.cloneRange();
      preCaretRange.selectNodeContents(element);
      preCaretRange.setEnd(range.endContainer, range.endOffset);
      return preCaretRange.toString().length;
    };

    const restoreCaretPosition = (element, offset) => {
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

      selection.removeAllRanges();
      selection.addRange(range);
    };

    watch(
        () => props.modelValue,
        () => {
          updateHTML();
        }
    );

    onMounted(() => {
      updateHTML();
    });

    const editableStyles = {
      border: "1px solid #231F1F",
    };

    return {
      editableDiv,
      focused,
      handleInput,
      editableStyles,
      currentPlaceholder,
      isEmpty,
      ...props,
    };
  },
  methods: {
    handleMouseOver() {
      console.log('mouse over', 'focused', this.focused, 'empty', this.isEmpty)
      if (this.focused || !this.isEmpty) {
          return
      }
      this.currentPlaceholder = this.hoverPlaceholder
      console.log(this.placeholder)
      this.editableStyles.border = "1px solid #73DC8C"
    },
    handleMouseOut() {
      console.log('mouse out', 'focused', this.focused, 'empty', this.isEmpty)
      if (this.focused || !this.isEmpty) {
        return
      }
      this.currentPlaceholder=this.placeholder
      this.editableStyles.border = "1px solid #231F1F"
    },
    handleFocus() {
      console.log('mouse focus', 'focused', this.focused, 'empty', this.isEmpty)
      this.focused = true
      this.currentPlaceholder=''
      this.editableStyles.border = "1px solid #80E6C4"
    },
    handleBlur() {
      console.log('mouse blur', 'focused', this.focused, 'empty', this.isEmpty)
      if (!this.isEmpty) {
        return
      }
      this.focused = false
      this.currentPlaceholder=this.placeholder
      this.editableStyles.border = "1px solid #231F1F"
    }
  },
};
</script>

<template>
  <div @mouseover="this.handleMouseOver"
       @mouseout="this.handleMouseOut"
       :style="editableStyles"
       class="urlInputterWrap">
    <div class="placeholder">{{ this.currentPlaceholder }}</div>
    <div
         contenteditable="true"
         class="urlInputter"
         :class="isEmpty ? 'empty' : ''"
         @input="handleInput"
         @focus="this.handleFocus"
         @blur="this.handleBlur"
         ref="editableDiv">
    </div>
  </div>
</template>

<style scoped>

.urlInputterWrap {
  display: flex;
  align-items: center;
  width: 100%;
  background-color: #231F1F;
  border-radius: 25px;
  height: 40px;
  position: relative;
  overflow: hidden;
}

.urlInputter {
  caret-color: #63e2b7;
  padding-left: 14px;
  cursor: text;
  white-space: nowrap;
  width: 100%;
  border: none;
  outline: none;
  background-color: transparent;
  color: #fff;
  font-size: 16px;
  transition: box-shadow 0.3s var(cubic-bezier(0.4, 0, 0.2, 1));
}

.urlInputter.empty {
  height: 50%;
}

.urlInputterWrap:focus-within {
  box-shadow: 0 0 8px 0 rgba(99, 226, 183, 0.3);
  border: 1px solid #80E6C4;
}

.placeholder {
  padding-left: 10px;
  color: #767474;
  pointer-events: none;
  user-select: none;
  position: absolute;
  transition: opacity 0.3s ease;
}

.urlInputter:empty + .placeholder {
  opacity: 1; /* Show placeholder when the div is empty */
}
</style>
