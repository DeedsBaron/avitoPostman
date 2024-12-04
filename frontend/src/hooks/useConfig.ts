import {darkTheme, GlobalTheme} from 'naive-ui'
import { ref } from 'vue'

const theme = ref<GlobalTheme | null>(null)
export default () => {
	const changeTheme = () => {
		if (theme.value === null) {
			theme.value = darkTheme as GlobalTheme
		} else {
			theme.value = null
		}
	}

	theme.value = darkTheme as GlobalTheme

	return {
		theme,
		changeTheme,
	}
}
