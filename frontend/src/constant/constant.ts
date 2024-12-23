export const LOCAL = 'local'
export const STAGING = 'staging'
export const PROD = 'prod'

export const ENV_LIST = [
    {
        label: 'Local',
        key: LOCAL,
        url:'http://localhost:',
    },
    {
        label: 'Stg',
        key: STAGING,
        url: 'http://staging.k.avito.ru/'
    },
    {
        label: 'Prod',
        key: PROD,
        url: 'https://prod.k.avito.ru/'
    },
]

export const ACTION_DELETE = 'delete'
export const ACTION_SYNC = 'sync'
export const ACTION_ADD_HANDLER = 'add_handler'
export const ACTION_ADD_SERVICE = 'add_service'
export const ACTION_IMPORT_FROM_CURL = 'import_from_curl'



export const SERVICE_ACTIONS_LIST = [
    {
        label: 'Sync with PAAS',
        key: ACTION_SYNC,
        tooltip: 'Синхронизация актуального состоянии всех ручек сервиса с PAAS'
    },
    {
        label: 'Delete',
        key: ACTION_DELETE,
    },
    {
        label: 'Add custom handler',
        key: ACTION_ADD_HANDLER,
    }
]

export const ADDING_ACTIONS_LIST = [
    {
        label: 'Add custom service',
        key: ACTION_ADD_SERVICE,
    },
    {
        label: 'Import from cURL',
        key: ACTION_IMPORT_FROM_CURL,
    },
]

export const METHODS_ACTIONS_LIST = [
    {
        label: 'Delete',
        key: ACTION_DELETE,
    },
    {
        label: 'Sync JSON',
        key: ACTION_SYNC,
    },
]

export const LOGIN_TEXT = [
    'Собираем шестеренки ⚙️',
    'Поднимаем ресурсы 🏗️',
    'Выполняем вход 🔧',
    'Полируем код ⚒️',
    'Генерируем спасибосы 🙏',
    'Make avito great again 🚀',
]
