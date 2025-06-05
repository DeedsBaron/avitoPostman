<script lang="ts">
import {defineComponent} from 'vue'
import useConfig from "../../hooks/useConfig";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";
import {TrashCan} from '@vicons/carbon'
import {useNotification} from "naive-ui";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";
import Inputter from "@/components/http/Inputter.vue";
import {PROD} from "@/constant/constant";

export default defineComponent({
	props: {
		busType: {
			type: String,
			default: '',
		}
	},
	components: {Inputter, MonacoEditorTooltip, TrashCan},
	name: 'Produce',
	setup(props) {
		const {theme, changeTheme} = useConfig()
		const favDatabusStore = useFavouriteDatabusStore()
		const notification = useNotification()
		const updateProduceMessages = (index: number, fieldValue: string) => {
			favDatabusStore.updateProduceMessagesKey(index, notification, fieldValue);
		};

		const handleDelete = (index: number) => {
			favDatabusStore.deleteProduceMessage(index, notification);
		};

		const handleAdd = () => {
			favDatabusStore.addProduceMessage()
		};

		return {
			notification,
			handleAdd,
			handleDelete,
			updateProduceMessages,
			theme,
			changeTheme,
			favDatabusStore,
			props,
		}
	},
	mounted() {
		const prodEnv = this.favDatabusStore.selectedNodeInfo?.dropDownEnv.find((method: any) => method.key === PROD)
		if (prodEnv) {
			prodEnv.disabled = true
		}
	}
})
</script>

<template>
	<div class="produce-wrap">
		<n-scrollbar style="max-height: 90vh; background-color: #231F1F">
			<n-flex v-for="(msg, index) in favDatabusStore.getDatabusProduceMessages"
			        :key="index"
			        class="msg-wrap"
			        justify="start"
			        :wrap="false"
			        align="center"
			        :size="1">
				<Inputter class="produce-inputter"
				          placeholder="Key 🗝️"
				          hoverPlaceholder="Can be empty"
				          :value="msg.key"
				          @update:value="(newValue: any) => updateProduceMessages(index, newValue)"
				>
				</Inputter>
				<div class="monaco-message-editor-wrap">
					<MonacoEditorTooltip
						:can-edit="true"
						:monaco-id="'monaco-message-editor' + index"
						color="#231F1F"
						v-model:editorValue="favDatabusStore.getDatabusProduceMessages[index].message"
					></MonacoEditorTooltip>
				</div>
				<div class="text-wrap-produce"
				     @click="handleDelete(index)">
					<n-flex justify="start"
					        :wrap="false"
					        align="center"
					        :size="1">
						<n-icon
							class="curl-icon"
							size="25">
							<TrashCan/>
						</n-icon>
					</n-flex>
				</div>
			</n-flex>
			<n-flex justify="center">
				<n-button class="addButton"
				          round
				          @click="handleAdd">
					+
				</n-button>
			</n-flex>
		</n-scrollbar>
	</div>
</template>

<style>

.monaco-message-editor-wrap {
	width: 100%;
	height: 100%;
	border-radius: 15px;
	padding: 10px;
	background-color: #2C2827;
	margin-left: 10px;
}

.produce-inputter {
	background-color: #2C2827;
	max-width: 200px;
}

.produce-wrap {
	padding-top: 1px;
	height: 100vh;
	background-color: #231F1F;
	border-top-left-radius: 15px;
	border-top-right-radius: 15px;
}

.addButton {
	margin-top: 15px;
	width: 90%;
	background-color: #231F1F;
	color: #404043;
}

.msg-wrap {
	padding: 10px;
	border-top-left-radius: 15px !important;
	border-top-right-radius: 15px !important;
}

.curl-icon {
	margin-right: 10px;
}

.text-wrap-produce {
	margin-left: 10px;
}

.text-wrap-produce:hover .curl-icon {
	transform: scale(1.3); /* Slight zoom effect */
	opacity: 0.8; /* Optional fade effect */
	transition: transform 1s ease, opacity 0.3s ease;
	color: #73DC8C
}

.text-wrap-produce:active .curl-icon {
	transform: scale(0.7); /* Slight shrink effect on click */
	transition: transform 1s ease;
}

.topic-wrap {
	max-width: 30vw;
}

</style>