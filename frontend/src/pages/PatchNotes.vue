<script lang="ts">
import useConfig from "@/hooks/useConfig";
import Test from "../assets/patch_notes.md";
import ServicesLister from "@/components/http/ServicesLister.vue";
import FavouriteServicesTree from "@/components/http/FavouriteServicesTree.vue";

export default {
  name: 'PatchNotes',
  components: {FavouriteServicesTree, ServicesLister, Test},

  setup() {
    const {theme, changeTheme} = useConfig();

    return {
      theme,
      changeTheme,
      Test,
    };
  },
}
</script>

<template>
  <div class="background">
    <n-scrollbar class="patch-notes-scroll">
      <div>
        <Test class="patch-notes"></Test>
      </div>
    </n-scrollbar>
  </div>
  <div class="box">
    <div class="box-inner"></div>
  </div>
</template>

<style>
.background {
  margin-right: 24px;
  padding-left: 24px;
  margin-top: 14px;
  padding-top: 2px;
  padding-bottom: 24px;
  border-radius: 15px;
  height: 99vh;
  background-color: #231F1F;
  width: unset;
}
.patch-notes-scroll {
  height: 83vh;
  background-color: #231F1F;
  width: unset;
}

pre {
  padding: 10px;
  border-radius: 5px;
  overflow-x: auto;
}

code {
  font-family: 'Courier New', Courier, monospace;
  background: #303236;
  padding: 5px;
  border-radius: 5px;
}

.patch-notes {
  font-family: 'SansSerif', sans-serif;
  max-width: 70vw;
}

.box {
  position: absolute;
  box-sizing: border-box;
  padding-right: 24px;
  bottom: 0;
  width: 100%;
  height: 50%;
  z-index: 1000;
}

.box:before {
  position: absolute;
  width: calc(100% + 30px);
  height: calc(100% + 30px);
  top: 50%; left: 50%;
  transform: translate(-50%, -50%) scale(.7);
  filter: blur(0);
  opacity: 1;
  transition: all 450ms cubic-bezier(0.23, 1, 0.32, 1);
}
.box:hover:before {
  transform: translate(-50%, -50%) scale(1);
  filter: blur(50px);
}
.box-inner {
  position: relative;
  width: 100%;
  height: 100%;
  margin-top: 20px;
}
.box:before,
.box-inner {

  background-image:
      url("data:image/svg+xml;charset=UTF-8,%3csvg xmlns='http://www.w3.org/2000/svg' width='1600' height='198'%3e%3cdefs%3e%3clinearGradient id='a' x1='50%25' x2='50%25' y1='-10.959%25' y2='100%25'%3e%3cstop stop-color='%23ffffff' stop-opacity='.25' offset='0%25'/%3e%3cstop stop-color='%23ffffff' offset='100%25'/%3e%3c/linearGradient%3e%3c/defs%3e%3cpath fill='url(%23a)' fill-rule='evenodd' d='M.005 121C311 121 409.898-.25 811 0c400 0 500 121 789 121v77H0s.005-48 .005-77z'/%3e%3c/svg%3e"),
      url("data:image/svg+xml;charset=UTF-8,%3csvg xmlns='http://www.w3.org/2000/svg' width='1600' height='198'%3e%3cdefs%3e%3clinearGradient id='a' x1='50%25' x2='50%25' y1='-10.959%25' y2='100%25'%3e%3cstop stop-color='%23ffffff' stop-opacity='.25' offset='0%25'/%3e%3cstop stop-color='%23ffffff' offset='100%25'/%3e%3c/linearGradient%3e%3c/defs%3e%3cpath fill='url(%23a)' fill-rule='evenodd' d='M.005 121C311 121 409.898-.25 811 0c400 0 500 121 789 121v77H0s.005-48 .005-77z'/%3e%3c/svg%3e"),
      url("data:image/svg+xml;charset=UTF-8,%3csvg xmlns='http://www.w3.org/2000/svg' width='1600' height='198'%3e%3cdefs%3e%3clinearGradient id='a' x1='50%25' x2='50%25' y1='-10.959%25' y2='100%25'%3e%3cstop stop-color='%23ffffff' stop-opacity='.25' offset='0%25'/%3e%3cstop stop-color='%23ffffff' offset='100%25'/%3e%3c/linearGradient%3e%3c/defs%3e%3cpath fill='url(%23a)' fill-rule='evenodd' d='M.005 121C311 121 409.898-.25 811 0c400 0 500 121 789 121v77H0s.005-48 .005-77z'/%3e%3c/svg%3e");
  background-repeat: repeat-x;
  background-size: 1600px 50%;
  background-position: -200px 150%, -50px 170%, -500px 130%;

  animation: 200s waves linear infinite forwards;
}

@keyframes waves {
  to {
    background-position: 1600px 130%, 3150px 130%, 5300px 130%;
  }
}
</style>
