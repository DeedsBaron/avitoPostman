<template>
  <svg id="_Слой_1" data-name="Слой_1" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22.02 10" class="get-icon">
    <polygon points="9.02 0 9.02 2 11.02 2 13.02 2 15.02 2 15.02 0 9.02 0"/>
    <rect x="9.02" y="2" width="2" height="8"/>
    <path d="M22.02,0h-6v2h2v8h2V2h2V0Z"/>
    <polygon points="5.02 4 2.02 4 2.02 0 .02 0 .02 10 2.02 10 2.02 6 5.02 6 5.02 10 7.02 10 7.02 4 5.02 4 5.02 4"/>
    <rect x="5.02" y="0" width="2" height="2"/>
    <rect x="2.02" y="8" width="3" height="2"/>
    <rect x="2.02" y="0" width="3" height="2"/>
    <rect x="9.02" y="4" width="6" height="2"/>
    <rect x="9.02" y="8" width="6" height="2"/>
  </svg>
</template>

<script>
export default {
  name: 'GetIcon',
  props: {
    size: {
      type: [String, Number],
      default: '1em',
    },
  },
};
</script>

<style scoped>
.get-icon {
  display: inline-block;
  vertical-align: middle;
}
</style>
