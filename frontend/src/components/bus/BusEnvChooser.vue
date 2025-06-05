<script lang="ts">
import useConfig from "../../hooks/useConfig";
import {onMounted, onUnmounted, ref, VNode, h} from "vue";
import {PROD} from "@/constant/constant";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import type {DropdownGroupOption, DropdownOption} from 'naive-ui'
import {NTooltip, useNotification} from 'naive-ui'

export default {
	name: 'BusEnvChooser',
	components: {NTooltip},
	data: function () {
		// config
		const {theme, changeTheme,} = useConfig()
		const favDatabusStore = useFavouriteDatabusStore()
		const isFlashing = ref(false);
		let startIntervalId: NodeJS.Timeout | null = null;

		const stopFlashing = () => {
			if (startIntervalId !== null) {
				clearInterval(startIntervalId);
				startIntervalId = null;
				isFlashing.value = false;
			}
		};

		const unsubSelectedEnv = favDatabusStore.$onAction(({name, after}) => {
			if (name === "setSelectedEnv") {
				after(() => {
					console.log("fav store setSelectedEnv updated: stopping to flash");
					stopFlashing()
				});
			}
		});

		const unsubSetSelectedNode = favDatabusStore.$onAction(({name, after}) => {
			if (name === "setSelectedNodeInfo") {
				after(() => {
					if (favDatabusStore.selectedNodeInfo.env != '') {
						this.handleSelect(favDatabusStore.selectedNodeInfo.env)
						stopFlashing()
					} else {
						favDatabusStore.setSelectedEnv(null, notification)
						startIntervalId = setInterval(() => {
							isFlashing.value = !isFlashing.value;
						}, 2000);
					}
				});
			}
		});

		onMounted(() => {
			if (favDatabusStore.selectedNodeInfo.topicName != '') {
				favDatabusStore.fetchLocalBusServices(notification)
			}
			if (favDatabusStore.selectedNodeInfo.env != '') {
				return
			}
			// startIntervalId = setInterval(() => {
			// 	isFlashing.value = !isFlashing.value;
			// }, 2000);
		});

		onUnmounted(() => {
			unsubSelectedEnv()
			unsubSetSelectedNode()
			stopFlashing()
		});

		const notification = useNotification();

		return {
			theme,
			changeTheme,
			favDatabusStore,
			startIntervalId,
			isFlashing,
			notification,
			renderOption: ({
				               node,
				               option
			               }: {
				node: VNode
				option: DropdownOption | DropdownGroupOption
			}) => {
				// If this option is disabled, wrap it in a tooltip.
				if ((option as DropdownOption).disabled) {
					return h(
						NTooltip,
						{ keepAliveOnHover: false, style: { width: "max-content" } },
						{
							trigger: () => [node],
							default: () => (option as DropdownOption).key === PROD ?
								'нельзя продьюсить в прод' : 'avito service debug не запущен',
						}
					);
				}

				// Otherwise, just render the node normally.
				return node;
			},
		}
	},
	computed: {
		isProdEnv() {
			return this.favDatabusStore.getSelectedEnv != null && this.favDatabusStore.getSelectedEnv.key == PROD
		},
		disabled() {
			return this.favDatabusStore.selectedNodeInfo?.topicName == "";
		}
	},
	methods: {
		handleSelect(key: string | number) {
			if (this.favDatabusStore.selectedNodeInfo.topicName != '') {
				const {dropDownEnv} = this.favDatabusStore.selectedNodeInfo;
				for (const envEntry of dropDownEnv) {
					if (envEntry.children) {
						const match = envEntry.children.find((child: any) => child.key === key);
						if (match) {
							this.favDatabusStore.setSelectedEnv(match, this.notification);
							return;
						}
					} else {
						if (envEntry.key === key) {
							this.favDatabusStore.setSelectedEnv(envEntry, this.notification);
							return;
						}
					}
				}
			}
		},
	},
}

</script>

<template>
	<n-dropdown
		class="env-chooser"
		:class="disabled ? 'disabled' : ''"
		placement="bottom-start"
		trigger="click"
		:options="favDatabusStore.selectedNodeInfo?.dropDownEnv"
		@select="handleSelect"
		:render-option="renderOption"
	>
		<n-button class="button"
		          :class="disabled ? 'disabled' : isFlashing ? 'flashing' : isProdEnv ? 'prod' : 'non-prod'"
		          round size="large"
		          @click="favDatabusStore.fetchLocalBusServices(notification)"
		>
			{{ favDatabusStore.getSelectedEnv == null ? 'ENV' : favDatabusStore.getSelectedEnv.label }}
		</n-button>
	</n-dropdown>
</template>

<style>
.button.prod {
	background-color: #FFA24E;
}

.button {
	background-color: #73DC8C;
	transition: background-color 0.7s cubic-bezier(0.42, 0, 0.58, 1), color 0.7s linear;
}

.button.flashing {
	background-color: #231F1F;
	color: #73DC8C
}

.env-chooser.disabled {
	pointer-events: none;
	opacity: 0.5;
}

.button.disabled {
	pointer-events: none;
	opacity: 0.5;
}


</style>