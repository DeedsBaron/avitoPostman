<template>
  <svg id="_Слой_1" data-name="Слой_1" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32.07 10">
    <path d="M5,0H0v10h2v-3h3c1.1,0,2-.9,2-2v-3c0-1.1-.9-2-2-2ZM2,5v-3h3v3s-3,0-3,0Z"/>
    <path d="M13.69,0v6h-3V0h-2v10h2v-4h3v4h2V0h-2Z"/>
    <rect x="2" y="5" width="3" height="2"/>
    <rect x="10.23" y="8" width="3.55" height="2"/>
    <rect x="10.27" width="4.17" height="2"/>
    <path d="M32.07,0h-6v2h2v8h2V2h2V0Z"/>
    <rect x="17.37" y="8" width="2" height="2"/>
    <polygon points="22.37 4 19.37 4 19.37 0 17.37 0 17.37 6 19.37 6 22.37 6 22.37 10 24.37 10 24.37 4 22.37 4"/>
    <rect x="22.37" width="2" height="2"/>
    <polyline points="22.37 2 18.79 2 18.79 0 22.37 0 22.37 2"/>
    <rect x="18.96" y="8" width="4.17" height="2"/>
  </svg>
</template>

<script>
export default {
  name: 'PostIcon',
  props: {
    size: {
      type: [String, Number],
      default: '1em',
    },
  },
};
</script>

<style scoped>
.post-icon {
  display: inline-block;
  vertical-align: middle;
}
</style>
