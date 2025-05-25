import {h, VNode} from "vue";
import {GetIcon, HeadIcon, PostIcon,PatchIcon,PutIcon,OptionsIcon,DeleteIcon} from "@/icons";

export const RESOURCE_MANAGER_SERVICE_NAME = "resource-manager"
export const RESOURCE_MANAGER_DOMAIN = "https://resource-manager.k.avito.ru/"

export const LOCAL = 'local'
export const STAGING = 'staging'
export const PROD = 'prod'

export const BUS_TYPE_DATABUS = "databus"
export const BUS_TYPE_QUEUES = "queues"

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

export const METHOD_TYPE_GET = 'GET'
export const METHOD_TYPE_HEAD = 'HEAD'
export const METHOD_TYPE_POST = 'POST'
export const METHOD_TYPE_PUT = 'PUT'
export const METHOD_TYPE_PATCH = 'PATCH'
export const METHOD_TYPE_DELETE = 'DELETE'
export const METHOD_TYPE_OPTIONS = 'OPTIONS'

export const METHOD_TYPE_COLOR_MAP: { [key: string]: string } = {
    [METHOD_TYPE_GET]: '#73DC8C',
    [METHOD_TYPE_HEAD]: '#73DC8C',
    [METHOD_TYPE_POST]: '#DCDE52',
    [METHOD_TYPE_PUT]: '#FFA24E',
    [METHOD_TYPE_PATCH]: '#FFA24E',
    [METHOD_TYPE_DELETE]: '#FF665B',
    [METHOD_TYPE_OPTIONS]: '#8CB4CD',
}

export const METHOD_TYPE_RENDER_ICON: { [key: string]: VNode } = {
    [METHOD_TYPE_GET]: h(GetIcon),
    [METHOD_TYPE_HEAD]: h(HeadIcon),
    [METHOD_TYPE_POST]: h(PostIcon),
    [METHOD_TYPE_PUT]: h(PutIcon),
    [METHOD_TYPE_PATCH]: h(PatchIcon),
    [METHOD_TYPE_DELETE]: h(DeleteIcon),
    [METHOD_TYPE_OPTIONS]: h(OptionsIcon),
}

export const METHODS_TYPE = Object.keys(METHOD_TYPE_COLOR_MAP).map((key: string) => ({
    label: () => h("span", {
        style: {
            color: METHOD_TYPE_COLOR_MAP[key]
        },
    }, key),
    key,
}))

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

export const BUS_ACTIONS_LIST = [
    {
        label: 'Delete',
        key: ACTION_DELETE,
    },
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
