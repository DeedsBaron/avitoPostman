<script lang="ts">
import useConfig from "../../hooks/useConfig";
import {ref} from "vue";

export default {
  props: {
    placeholder: {
      type: String,
      default: '',
    },
    hoverPlaceholder: {
      type: String,
      default: '',
    },
    modelValue: {
      type: String,
      default: '',
    },
    round: {
      type: Boolean,
      default: true,
    },
  },
  name: 'Inputter',
  methods: {
    handleMouseOver() {
      this.currentPlaceholder = this.hoverPlaceholder
    },
    handleMouseOut() {
      if (!this.focused) {
        this.currentPlaceholder=this.placeholder
      }
    },
    handleFocus() {
      this.focused = true
      this.currentPlaceholder=''
    },
    handleBlur() {
      this.focused = false
      this.currentPlaceholder=this.placeholder
    }
  },
  setup(props) {
    // config
    const {theme, changeTheme,} = useConfig()
    const currentPlaceholder = ref(props.placeholder)
    return {
      theme,
      changeTheme,
      focused: false,
      currentPlaceholder,
    }
  },
}

</script>

<template>
  <n-input
      size="large"
      :round="round"
      :placeholder="currentPlaceholder"
      :value="modelValue"
      @update:value="$emit('update:modelValue', $event)"
      @blur="handleBlur"
      @focus="handleFocus"
      @mouseover="handleMouseOver"
      @mouseout="handleMouseOut" />
</template>

<style>
</style>