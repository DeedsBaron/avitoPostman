<script lang="ts">
import {defineComponent} from 'vue'
import useConfig from "../hooks/useConfig";

export default defineComponent({
  name: 'RequestHeaders',
  setup() {
    const {theme, changeTheme} = useConfig()

    return {
      theme,
      changeTheme,
    }
  },
})
</script>

<template>
  <n-table striped>
    <thead>
    <tr>
      <th>Abandon</th>
      <th>Abnormal</th>
      <th>Abolish</th>
      <th>...</th>
      <th>It's hard to learn words</th>
    </tr>
    </thead>
    <tbody>
    <tr>
      <td>放弃</td>
      <td>反常的</td>
      <td>彻底废除</td>
      <td>...</td>
      <td>Damn it! I can't remember those words.</td>
    </tr>
    <tr>
      <td>...</td>
      <td>...</td>
      <td>...</td>
      <td>...</td>
      <td>...</td>
    </tr>
    <tr>
      <td>...</td>
      <td>...</td>
      <td>...</td>
      <td>...</td>
      <td>...</td>
    </tr>
    </tbody>
  </n-table>
</template>

<style>
</style>