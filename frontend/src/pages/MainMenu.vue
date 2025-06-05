<script lang="ts"
        xmlns="http://www.w3.org/1999/html">
import useConfig from "../hooks/useConfig"
import {useNotification} from "naive-ui";
import {HttpFilled, NewReleasesOutlined, NewReleasesTwotone, SignpostOutlined, SignpostTwotone} from "@vicons/material"
import {Bus} from "@vicons/fa";
import {ref} from "vue";
import {useRouter} from "vue-router";
import {AvitoIcon} from "@/icons"
import {EventsOn, EventsOff} from "../../wailsjs/runtime";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";

export default {
	name: 'MainMenu',
	components: {
		NewReleasesOutlined, NewReleasesTwotone, SignpostOutlined, SignpostTwotone, Bus, HttpFilled, AvitoIcon
	},

	setup() {
		const {theme, changeTheme} = useConfig()
		const notification = useNotification()
		const isFirstIconHovered = ref(false)
		const isSecondIconHovered = ref(false)
		const isThirdIconHovered = ref(false)
		const router = useRouter();
		const favDatabusStore = useFavouriteDatabusStore()

		return {
			isFirstIconHovered,
			isSecondIconHovered,
			isThirdIconHovered,
			theme,
			changeTheme,
			notification,
			NewReleasesTwotone,
			NewReleasesOutlined,
			SignpostOutlined,
			SignpostTwotone,
			HttpFilled,
			Bus,
			AvitoIcon,
			router,
			favDatabusStore,
		};
	},
	beforeUnmount() {
		console.log('before unmount main menu off consumer events')
		EventsOff('msgConsumed')
	},
	mounted() {
		console.log('mounted main menu registered consumer events')

		EventsOn('msgConsumed', (data: any) => {
			this.favDatabusStore.addConsumedMessage({
				payload: data.Payload,
				timestamp: data.Timestamp,
				key: data.Key,
				topicName: data.TopicName,
			})
		})
	}
}
</script>

<template>
	<n-layout style="height: 100vh">
		<n-layout has-sider
		          position="absolute">
			<n-layout-sider :show-collapsed-content=false
			                collapse-mode="width"
			                :collapsed-width="0"
			                :width="60"
			                show-trigger="arrow-circle"
			                content-style="padding: 24px 0px 0px 0px"
			>
				<n-flex vertical
				        :size=30
				        justify="center"
				        align="center">
					<n-icon class="menu-icon"
					        @mouseover="isFirstIconHovered = true"
					        @mouseleave="isFirstIconHovered = false"
					        @click="router.push('/main/patch-notes')"
					        :size=40
					        color="#73DC8C"
					        :component="AvitoIcon"></n-icon>
					<n-icon class="menu-icon"
					        @mouseover="isSecondIconHovered = true"
					        @mouseleave="isSecondIconHovered = false"
					        @click="router.push('/main/postman/body')"
					        :size=40
					        color="#DCDE52"
					        :component="isSecondIconHovered ? HttpFilled : HttpFilled"></n-icon>
					<n-tooltip trigger="hover"
					           placement="bottom">
						<template #trigger>
							<n-icon class="menu-icon"
							        @mouseover="isThirdIconHovered = true"
							        @mouseleave="isThirdIconHovered = false"
							        @click="router.push('/main/data-bus')"
							        :size=35
							        color="#4B78E6"
							        :component="isThirdIconHovered ? Bus : Bus"></n-icon>
						</template>
						Databus
					</n-tooltip>
				</n-flex>
			</n-layout-sider>
			<n-layout-content :native-scrollbar="true">
				<router-view></router-view>
			</n-layout-content>
		</n-layout>
	</n-layout>
</template>

<style scoped>
.n-split {
	--n-resize-trigger-color: #1C1818 !important;
}

.menu-icon {
	transform: scale(1); /* Default size */
	opacity: 1; /* Default opacity */
	transition: transform 0.8s cubic-bezier(0.25, 0.1, 0.25, 1), opacity 0.8s ease-in-out;
}

.menu-icon:hover {
	transform: scale(1.1); /* Slight zoom effect */
	opacity: 0.8; /* Optional fade effect */
}

.menu-icon:active {
	transform: scale(0.9); /* Slight shrink effect on click */
	transition: transform 0.4s cubic-bezier(0.33, 1, 0.68, 1); /* Faster response for clicks */
}

::v-deep .n-data-table-thead {
	user-select: none;
	-webkit-user-select: none;
	-ms-user-select: none;
}

</style>