import {createRouter, createWebHashHistory} from 'vue-router';
import {MainMenu, Login, PatchNotes, Postman} from "../pages";
import RequestHeaders from "@/components/RequestHeaders.vue";
import MonacoEditor from "@/components/MonacoEditor.vue";

const routes = [
    {
        path: '/login',
        name: 'login',
        component: Login,
    },
    {
        path: '/main',
        name: 'main',
        component: MainMenu,
        redirect: '/main/postman/body',
        children: [
            {
                path: 'postman',
                name: 'postman',
                component: Postman,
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
            {
                path: 'patch-notes',
                name: 'patch',
                component: PatchNotes,
            }
        ]
    },
];

const router = createRouter({
    history: createWebHashHistory(import.meta.env.BASE_URL),
    routes,
});


export default router;
