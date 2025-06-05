<script lang="ts">
import {defineComponent, ref, nextTick, h} from 'vue'
import {useFavouriteDatabusStore, ConsumedInfo} from "@/store/fauvoriteDatabus";
import {TrashCan} from '@vicons/carbon'
import {DataTableInst, useNotification, NGradientText} from "naive-ui";
import MonacoEditorTooltip from "@/components/bus/MonacoEditorTooltip.vue";
import Inputter from "@/components/http/Inputter.vue";
import {TopicRound} from "@vicons/material";
import {QuestionCircle20Regular, StarEmphasis20Regular} from "@vicons/fluent";
import {PROD} from "@/constant/constant";

interface RowData {
	msgKey: string
	msgValue: string
	timestamp: string
	timestampValue: number
}

export default defineComponent({
	props: {
		busType: {
			type: String,
			default: '',
		},
	},
	components: {QuestionCircle20Regular, StarEmphasis20Regular, TopicRound, Inputter, MonacoEditorTooltip, TrashCan},
	name: 'Consume',
	setup(props) {
		const favDatabusStore = useFavouriteDatabusStore()
		const notification = useNotification()
		const tableRef = ref<DataTableInst | null>(null)
		const searchKeyQuery = ref('')
		const searchValueQuery = ref('')

		const columns = [
			{
				title: () =>
					h(
						Inputter,
						{
							placeholder: 'Key 🔎',
							hoverPlaceholder: 'Enter key',
							round: true,
							modelValue: searchKeyQuery.value,
							'onUpdate:modelValue': (v: string) => {
								searchKeyQuery.value = v
							},
						},
					),
				key: 'msgKey',
			},
			{
				title: () =>
					h(
						Inputter,
						{
							placeholder: 'Value 🔎',
							hoverPlaceholder: 'Enter value',
							round: true,
							modelValue: searchValueQuery.value,
							'onUpdate:modelValue': (v: string) => {
								searchValueQuery.value = v
							},
						},
					),
				key: 'msgValue',
			},
			{
				title: 'Timestamp',
				key: 'timestamp',
				sorter: (rowA: RowData, rowB: RowData) => {
					return rowA.timestampValue - rowB.timestampValue
				},
			}
		]

		function sortByTimestampDesc() {
			if (tableRef.value) {
				tableRef.value.sort('timestamp', 'descend')
			}
		}

		nextTick(() => {
			sortByTimestampDesc()
		})

		return {
			table:tableRef,
			notification,
			favDatabusStore,
			...props,
			columns,
			searchKeyQuery,
			searchValueQuery,
		}
	},
	computed: {
		tableData(): RowData[] {
			return this.favDatabusStore.selectedNodeInfo.consumedInfo.map((message: ConsumedInfo) => {
				const rawDate = new Date(message.timestamp)
				const pad2 = (n: number) => String(n).padStart(2, '0')

				const hh = pad2(rawDate.getHours())
				const mm = pad2(rawDate.getMinutes())
				const ss = pad2(rawDate.getSeconds())
				const dd = pad2(rawDate.getDate())
				const mo = pad2(rawDate.getMonth() + 1)
				const yy = String(rawDate.getFullYear()).slice(-2)

				return {
					msgKey: message.key,
					msgValue: message.payload,
					// Format: "hh:mm:ss dd:mm:yy"
					timestamp: `${hh}:${mm}:${ss} ${dd}/${mo}/${yy}`,
					timestampValue: rawDate.getTime()
				}
			})
		},
		filteredData(): RowData[] {
			// Normalize both queries to lowercase for case-insensitive matching:
			const keyQ = this.searchKeyQuery.trim().toLowerCase()
			const valQ = this.searchValueQuery.trim().toLowerCase()

			// If both are empty, return all rows:
			if (!keyQ && !valQ) {
				return this.tableData
			}

			// Otherwise, filter:
			return this.tableData.filter((row) => {
				const keyMatches = keyQ
					? row.msgKey.toLowerCase().includes(keyQ)
					: true
				const valMatches = valQ
					? row.msgValue.toLowerCase().includes(valQ)
					: true

				// Only include if it satisfies both non‐empty filters
				return keyMatches && valMatches
			})
		},
	},
	mounted() {
		const prodEnv = this.favDatabusStore.selectedNodeInfo?.dropDownEnv.find((method: any) => method.key === PROD)
		if (prodEnv) {
			prodEnv.disabled = false
		}
	},
})
</script>

<template>
	<div class="consume-wrap">
		<div class="table-wrapper">
			<n-data-table
				ref="table"
				class="data-table"
				:columns="columns"
				:data="filteredData"
				:style="{ height: '100%' }"
				flex-height
			/>
		</div>
	</div>
</template>

<style>

.consume-wrap {
	height: 100vh;
	background-color: #231F1F;
	border-top-left-radius: 15px;
	border-top-right-radius: 15px;
}

.table-wrapper {
	height: 100%;
}

</style>