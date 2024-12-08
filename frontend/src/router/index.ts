import {createRouter, createWebHashHistory} from 'vue-router';
import {Postman, Login} from "../pages";
import RequestHeaders from "@/components/RequestHeaders.vue";
import MonacoEditor from "@/components/MonacoEditor.vue";



const routes = [
    {
        path: '/login',
        name: 'login',
        component: Login,
    },
    {
        path: '/postman',
        name: 'postman',
        component: Postman,
        redirect: '/postman/body',
        children: [
            {
                path: 'headers',
                name: 'headers',
                component: RequestHeaders,
            },
            {
                path: 'body',
                name: 'body',
                component: MonacoEditor,
            },
        ]
    },
];

const router = createRouter({
    history: createWebHashHistory(import.meta.env.BASE_URL),
    routes,
});


export default router;
