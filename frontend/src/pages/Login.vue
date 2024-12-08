<script lang="ts">
import {useLoadingBar, useNotification} from 'naive-ui'
import {defineComponent, h, ref} from 'vue'
import {useRouter} from 'vue-router';
import {LOGIN_TEXT} from "@/constant/constant";
import {Init, IsLogged} from "../../wailsjs/go/services/App";
import {Now} from "@/helpers/utils";
import NotificationError from "@/components/NotificationError.vue";

export default defineComponent({
  setup() {
    const notification = useNotification()
    const loadBar = useLoadingBar()
    const router = useRouter();
    const placeholderText = ref(LOGIN_TEXT[2]);
    const isLogging = ref(false);
    const isDisabled = ref(true);


    return {
      isDisabled,
      notification,
      placeholderText,
      router,
      loadBar,
      isLogging,
    }
  },

  methods: {
    updatePlaceholder() {
      while (true) {
        const randomIndex = Math.floor(Math.random() * LOGIN_TEXT.length);
        const newPlaceholder = LOGIN_TEXT[randomIndex];
        if (newPlaceholder !== this.placeholderText) {
          this.placeholderText = newPlaceholder;
          break;
        }
      }
    },
    handleClick() {
      this.init()
    },
    init() {
      this.isLogging = true
      this.loadBar.start()

      IsLogged().then(result => {
        if (result) {
          this.isLogging = false
          this.loadBar.finish()
          this.router.push('/postman')

          return
        }
      })

      Init().then(() => {
            this.loadBar.finish()
            this.router.push('/postman')
          }
      ).catch(error => {
        let replacedErr = error.replace(/\u001b\[([0-9]{1,2})(;[0-9]{1,2})?m/g, '')
        console.log('replaced error', replacedErr)
        this.notification.error({
          title: 'Avito login failed',
          content: () =>
              h(NotificationError, {
                error: replacedErr,
              }),
          meta: Now(),
          keepAliveOnHover: true,
          closable: true,
        })
        this.isLogging = false
        this.loadBar.error()
        this.isDisabled = false
      })
    },
    onEscPress(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        console.log('esc pressed')
        this.notification.destroyAll()
      }
    },
  },

  mounted() {
    this.init()

    setInterval(() => {
      if (this.isLogging) {
        this.updatePlaceholder()
      } else {
        this.placeholderText = 'Нажмите для повторного входа 🔑'
      }
    }, 1500)

    window.addEventListener('keydown', this.onEscPress);
  },
})
</script>

<template>
  <div class="wrapper">
    <div class="loginer-container" :class="{ disabled: isDisabled }" @click="handleClick">
      <div class="loginer-text">
        {{ placeholderText }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.wrapper {
  margin: 0;
  padding: 0;
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: flex-end;
  background: url(@/assets/images/login_back.svg) no-repeat center center;
  background-size: contain;
  transition: transform 0.1s ease-out;
  will-change: transform;
}

.loginer-container {
  background-color: #231F1F;
  display: flex;
  justify-content: center;
  text-align: center;
  align-items: end;
  max-width: 400px;
  border-radius: 20px;
  width: 400px;
  box-shadow: 0 20px 25px rgba(0, 0, 0, 0.2);
  margin: 50px;
  padding: 5px; /* Button-like padding */
  cursor: pointer; /* Pointer cursor on hover */
  font-size: 16px;
  transition: background-color 0.3s, transform 0.2s; /* Smooth transition for hover */
  user-select: none; /* Prevent text selection */
}

.loginer-container.disabled {
  cursor: not-allowed; /* Disabled cursor */
}

.loginer-container:hover {
  border-radius: 20px;
  border-style: solid;
  border-color: #73DC8C;
}

.loginer-container:hover.disabled {
  border-color: transparent;
}

.loginer-text {
  color: #b1b0b0;
  margin: 10px;
}

</style>