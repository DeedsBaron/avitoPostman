<template>
  <svg id="_Слой_1" data-name="Слой_1" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32.07 10" class="delete-icon">
    <polygon points="9 0 9 2 11 2 13 2 15 2 15 0 9 0"/>
    <rect x="9" y="2" width="2" height="8"/>
    <rect x="17" y="0" width="2" height="2"/>
    <polygon points="19 8 19 10 21 10 23 10 23 8 19 8"/>
    <rect x="17" y="2" width="2" height="8"/>
    <polygon points="2 0 0 0 0 10 2 10 2 6 2 4 2 0"/>
    <polygon points="5 4 5 6 5 8 7 8 7 4 5 4"/>
    <rect x="2" y="8" width="3" height="2"/>
    <rect x="2" y="0" width="3" height="2"/>
    <rect x="9" y="4" width="6" height="2"/>
    <rect x="9" y="8" width="6" height="2"/>
    <polygon points="5 2 5 4 5 4.44 7 4.44 7 2 5 2"/>
    <path d="M5,0h0C6.1,0,7,.9,7,2h-2V0h0Z"/>
    <path d="M5,8h2c0,1.1-.9,2-2,2h0v-2h0Z"/>
  </svg>
</template>

<script>
export default {
  name: 'DeleteIcon',
  props: {
    size: {
      type: [String, Number],
      default: '1em',
    },
  },
};
</script>

<style scoped>
</style>
