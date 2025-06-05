<script lang="ts">
import {defineComponent, ref} from "vue";
import useConfig from "@/hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useDatabusStore} from "@/store/databus";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import {useResponseStore} from "@/store/response";
import EnvChooser from "@/components/http/EnvChooser.vue";
import Inputter from "@/components/http/Inputter.vue";
import {useNotification} from "naive-ui";
import MonacoEditor from "@/components/http/MonacoEditor.vue";
import UrlInputter from "@/components/http/UrlInputter.vue";
import {Copy, CopyOutline} from '@vicons/ionicons5'
import {
	BookStar24Filled,
	Checkmark12Filled,
	QuestionCircle20Filled,
	QuestionCircle20Regular,
	Stop20Filled
} from "@vicons/fluent";
import {TopicRound} from "@vicons/material";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";
import {BUS_TYPE_DATABUS} from "@/constant/constant";
import {useRoute, useRouter} from 'vue-router'
import BusEnvChooser from "@/components/bus/BusEnvChooser.vue";

export default defineComponent({
	components: {
		BusEnvChooser,
		MonacoEditorTooltip, TopicRound,
		BookStar24Filled,
		UrlInputter,
		MonacoEditor,
		Inputter,
		EnvChooser,
		Copy,
		CopyOutline,
		Checkmark12Filled,
		QuestionCircle20Regular,
		QuestionCircle20Filled,
		Stop20Filled
	},
	props: {
		busType: {
			type: String,
			default: '',
		}
	},
	name: 'ProduceConsume',
	setup(props) {
		const favStore = useFavouriteServiceStore()
		const favDatabusStore = useFavouriteDatabusStore()
		const databusStore = useDatabusStore()
		const responseStore = useResponseStore()
		const {theme, changeTheme} = useConfig()
		const notification = useNotification()
		const isInfoIconClicked = ref(false)
		const route = useRoute()
		const router = useRouter()
		const isCopied = ref(false)
		const isCopyIconHovered = ref(false)
		const isProducingLoading = ref(false)
		const isOffsetDropdownVisible = ref(false)

		const unsub = favDatabusStore.$onAction(({name, after}) => {
			if (name === "setSelectedEnv") {
				after(async () => {
					if (favDatabusStore.selectedNodeInfo.isConsuming) {
						await favDatabusStore.stopConsuming(props.busType, notification)
					}
				});
			}
		});


		return {
			theme,
			changeTheme,
			favStore,
			responseStore,
			notification,
			isInfoIconClicked,
			databusStore,
			favDatabusStore,
			Copy,
			CopyOutline,
			Checkmark12Filled,
			QuestionCircle20Regular,
			QuestionCircle20Filled,
			Stop20Filled,
			route,
			router,
			isCopied,
			isCopyIconHovered,
			isProducingLoading,
			isOffsetDropdownVisible,
			unsub,
			...props,
		}
	},
	unmounted() {
		document.removeEventListener('keydown', () => {
			this.isInfoIconClicked = false
		})
		this.unsub()
	},
	mounted() {
		document.addEventListener('keydown', (e) => {
			if (e.key === 'Escape') {
				this.isInfoIconClicked = false
			}
		})
		if (this.favDatabusStore.lastRouterNode === 'consume' ||
			this.favDatabusStore.lastRouterNode === 'produce') {
			this.router.push('/main/data-bus/' + this.favDatabusStore.lastRouterNode)
		}
	},
	methods: {
		handleInfo() {
			if (!this.disabled) {
				this.isInfoIconClicked = !this.isInfoIconClicked
			}
		},
		async produceMessages() {
			this.isProducingLoading = true
			await this.favDatabusStore.produceBusMessage(BUS_TYPE_DATABUS, this.notification)
			this.isProducingLoading = false

		},
		async copyTopicName() {
			try {
				await navigator.clipboard.writeText(this.favDatabusStore.selectedNodeInfo.topicName)
				this.isCopied = true

				setTimeout(() => {
					this.isCopied = false
				}, 1500)
			} catch (err) {
				this.notification.error({
					content: 'Failed to copy topic name',
				})
				console.error('copy failed', err)
			}
		},
		setLastDatabusChild(which: 'produce' | 'consume') {
			if (!this.disabled) {
				this.favDatabusStore.lastRouterNode = which
				this.router.push('/main/data-bus/' + which)
			}
		},

		async toogleConsuming(offset: string | number) {
			if (this.favDatabusStore.selectedNodeInfo.isConsuming) {
				await this.favDatabusStore.stopConsuming(this.busType, this.notification)
			} else {
				await this.favDatabusStore.startConsuming(this.busType, offset as string, this.notification)
			}
			this.isOffsetDropdownVisible = false
		},

		async stopButtonClick() {
			if (this.favDatabusStore.selectedNodeInfo?.isConsuming) {
				await this.toogleConsuming('')
				this.isOffsetDropdownVisible = false
			} else {
				this.isOffsetDropdownVisible = !this.isOffsetDropdownVisible
			}
		}
	},
	computed: {
		maxRows() {
			return Math.max(this.favDatabusStore.getProducers?.length, this.favDatabusStore.getConsumers?.length)
		},
		disabled() {
			return this.favDatabusStore.selectedNodeInfo.topicName == ''
		},
		dropdownOptions() {
			if (!this.favDatabusStore.selectedNodeInfo?.isConsuming) {
				return [
					{ key: 'newest', label: 'newest' },
					{ key: 'oldest', label: 'oldest' }
				]
			}
			return []
		}
	}
})
</script>

<template>
	<n-flex
		class="databus-header"
		justify="start"
		:wrap="false"
		align="center"
	>
		<BusEnvChooser></BusEnvChooser>

		<n-flex class="first-group"
		        justify="start"
		        :wrap="false"
		        align="center">

			<n-flex class="bus-text-wrap"
			        @click="setLastDatabusChild('produce')"
			        :class="{ 'disabled': disabled, 'selected': route.name == 'produce' }"
			        justify="start"
			        :wrap="false"
			        align="center"
			        :size="1">
				<span class="ellipsis">Produce</span>
			</n-flex>

			<n-flex class="bus-text-wrap"
			        @click="setLastDatabusChild('consume')"
			        :class="{ 'disabled': disabled, 'selected': route.name == 'consume' }"
			        justify="start"
			        :wrap="false"
			        align="center"
			        :size="1">
				<span class="ellipsis">Consume</span>
			</n-flex>

			<n-flex v-if="favDatabusStore.selectedNodeInfo.topicName != ''"
			        justify="start"
			        :wrap="false"
			        align="center"
			        :size="1"
			        class="bus-text-wrap"
			        :class="disabled ? 'disabled' : ''"
			        @click="copyTopicName"
			        @mouseover="disabled ? '' : isCopyIconHovered = true"
			        @mouseleave="disabled ? '' : isCopyIconHovered = false"
			>
				<span class="topic-ellipsis"
				      style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName }}</span>
				<n-icon class="copy-icon"
				        :component="isCopied ? Checkmark12Filled : isCopyIconHovered ? Copy : CopyOutline"
				        color="#DCDE52"
				/>
			</n-flex>
			<div class="text-wrap"
			     @click="handleInfo"
			     :class="disabled ? 'disabled' : ''"
			     style="margin-left: auto"
			>
				<n-flex justify="start"
				        :wrap="false"
				        align="center"
				        :size="1">
					<div class="bodyText">
						INFO
					</div>
					<n-icon class="question-icon"
					        size="20"
					        :component="isInfoIconClicked? QuestionCircle20Filled : QuestionCircle20Regular"
					        color="#73DC8C"
					/>
				</n-flex>
			</div>

		</n-flex>

		<n-flex
			style="margin-left: auto;"
			justify="start"
			align="center"
			:wrap="false">

			<n-button v-if="route.name == 'produce'"
			          class="bus-button"
			          :disabled="disabled"
			          :class="favDatabusStore.selectedNodeInfo.env == '' ? 'disabled' : ''"
			          round
			          size="large"
			          :loading=isProducingLoading
			          @click="produceMessages"
			>
				Produce
			</n-button>
			<n-dropdown v-else-if="route.name == 'consume'"
			            placement="bottom-start"
			            :show-arrow="true"
			            :show="isOffsetDropdownVisible"
			            :options="dropdownOptions"
			            @select="toogleConsuming"
			            @click="isOffsetDropdownVisible = true"
			            :disabled="favDatabusStore.selectedNodeInfo.env == ''"
			>
				<n-button
					class="bus-button"
					:class="disabled ? 'disabled' : ''"
					round
					size="large"
					@click="stopButtonClick"
					:disabled="favDatabusStore.selectedNodeInfo.env == ''"
				>
					<div v-if="!favDatabusStore.selectedNodeInfo.isConsuming">
						Consume
					</div>
					<n-icon v-else size="20">
						<Stop20Filled/>
					</n-icon>
				</n-button>
			</n-dropdown>
			<div v-else>
			</div>
		</n-flex>
	</n-flex>
	<div v-if="route.name == 'databus' && !isInfoIconClicked"
	     class="databus-title">
		<n-split v-if="isInfoIconClicked"
		         class="databus-resize-group"
		         :min="0.25"
		         :max="0.75"
		>
			<template #1>
				<router-view></router-view>
			</template>
			<template #2>
				<n-scrollbar class="bus-info-wrap">
					<n-thing>
						<template #avatar>
							<n-avatar>
								<n-icon color="#4B78E6">
									<TopicRound/>
								</n-icon>
							</n-avatar>
						</template>
						<template #header>
							<span style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName }}</span>
						</template>
						<template #description>
							{{ favDatabusStore.selectedNodeInfo?.description ?? '' }}
						</template>
						<MonacoEditorTooltip
							:can-edit="false"
							monaco-id="monaco-info"
							color="#231F1F"
							:editor-value="favDatabusStore.selectedNodeInfo.jsonSchema"
						>
						</MonacoEditorTooltip>
						<template #footer>
							<div><span style="color: #FFA24E">Owner:</span>
								{{ favDatabusStore.selectedNodeInfo.owner }} <br></div>
							<n-table class="table" :bordered="true" :single-line="false" size="small">
								<thead>
								<tr>
									<th v-if="favDatabusStore.getProducers" style="text-align: center"><span
										style="color: #8CB4CD">Producers</span></th>
									<th v-if="favDatabusStore.getConsumers" style="text-align: center"><span
										style="color: #8CB4CD">Consumers</span></th>
								</tr>
								</thead>
								<tbody>
								<tr v-for="rowIndex in maxRows" :key="rowIndex">
									<td v-if="favDatabusStore.getProducers?.length">
										{{ favDatabusStore.getProducers[rowIndex - 1] || '' }}
									</td>
									<td v-if="favDatabusStore.getConsumers?.length">
										{{ favDatabusStore.getConsumers[rowIndex - 1] || '' }}
									</td>
									<td v-else></td>
								</tr>
								</tbody>
							</n-table>
						</template>
					</n-thing>
				</n-scrollbar>
			</template>
		</n-split>
		<div v-else class="databus-title-text">
			Please select a topic, env and consume/produce action
		</div>
	</div>
	<n-split v-else-if="isInfoIconClicked"
	         class="databus-resize-group"
	         :min="0.25"
	         :max="0.75"
	>
		<template #1>
			<div class="databus-title">
				<div class="databus-title-text">
					<router-view></router-view>
				</div>
			</div>
		</template>
		<template #2>
			<n-scrollbar
				class="bus-info-wrap">
				<n-thing>
					<template #avatar>
						<n-avatar>
							<n-icon color="#4B78E6">
								<TopicRound/>
							</n-icon>
						</n-avatar>
					</template>
					<template #header>
						<span style="color: #DCDE52">{{ favDatabusStore.selectedNodeInfo.topicName }}</span>
					</template>
					<template #description>
						{{ favDatabusStore.selectedNodeInfo?.description ?? '' }}
					</template>
					<MonacoEditorTooltip
						:can-edit="false"
						monaco-id="monaco-info"
						color="#231F1F"
						:editor-value="favDatabusStore.selectedNodeInfo.jsonSchema"
					>
					</MonacoEditorTooltip>
					<template #footer>
						<div><span style="color: #FFA24E">Owner:</span> {{ favDatabusStore.selectedNodeInfo.owner }}
							<br></div>
						<n-table class="table" :bordered="true" :single-line="false" size="small">
							<thead>
							<tr>
								<th v-if="favDatabusStore.getProducers" style="text-align: center"><span
									style="color: #8CB4CD">Producers</span></th>
								<th v-if="favDatabusStore.getConsumers" style="text-align: center"><span
									style="color: #8CB4CD">Consumers</span></th>
							</tr>
							</thead>
							<tbody>
							<tr v-for="rowIndex in maxRows" :key="rowIndex">
								<td v-if="favDatabusStore.getProducers?.length">
									{{ favDatabusStore.getProducers[rowIndex - 1] || '' }}
								</td>
								<td v-if="favDatabusStore.getConsumers?.length">
									{{ favDatabusStore.getConsumers[rowIndex - 1] || '' }}
								</td>
								<td v-else></td>
							</tr>
							</tbody>
						</n-table>
					</template>
				</n-thing>
			</n-scrollbar>
		</template>
	</n-split>
	<div v-else>
		<router-view></router-view>
	</div>
</template>

<style>
.question-icon {
	padding-right: 5px;
}

.bus-info-wrap {
	border-radius: 15px;

	max-height: 96vh;
	padding: 10px;
}

.databus-resize-group {
	height: 100vh;
	background-color: #231F1F;
	border-top-left-radius: 15px;
	border-top-right-radius: 15px;
}

.bus-text-wrap.disabled {
	cursor: not-allowed;
	opacity: 0.5;
}

.bus-text-wrap {
	user-select: none;
	cursor: pointer;
	border-radius: 25px;
	min-width: 0;
	padding: 10px;
}

.first-group {
	min-width: 0;
	flex: 1;
	background-color: #231F1F;

	border-radius: 25px;
	overflow: hidden;
	display: inline-flex;
	align-items: center;
	position: relative;
	padding-left: 14px;
	padding-right: 14px;
	border: 1px solid #231F1F;
	width: 100%;
}

.bus-text-wrap.selected {
	color: #4B78E6;
}

.bus-text-wrap:hover {
	color: #4B78E6;
}

.databus-header {
	margin-top: 10px;
	margin-bottom: 10px;
}

.divider {
	height: 1px;
	background-color: #2D2929;
}

.text-wrap:hover .copy-icon {
	transform: scale(1.3); /* Slight zoom effect */
	opacity: 0.8; /* Optional fade effect */
	transition: transform 1s ease, opacity 0.3s ease;
}

.text-wrap:active .copy-icon {
	transform: scale(0.7); /* Slight shrink effect on click */
	transition: transform 1s ease;
}

.text.disabled {
	cursor: not-allowed;
	opacity: 0.5;
}

.databus-title {
	background-color: #231F1F;
	height: 100vh;
	display: flex; /* establish flex */
	justify-content: center; /* center horizontally */
	align-items: center; /* center vertically */
	width: 100%; /* fill the parent width */
	border-top-left-radius: 15px;
	border-top-right-radius: 15px;
}

.databus-title-text {
	color: #7D7A79;
}

.ellipsis {
	min-width: 3ch;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.topic-ellipsis {
	min-width: 3ch;
	max-width: 42ch;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.bus-button .disabled {
	cursor: not-allowed;
	opacity: 0.5;
}

</style>