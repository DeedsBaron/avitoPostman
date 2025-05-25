import {createRouter, createWebHashHistory} from 'vue-router';
import {MainMenu, Login, PatchNotes, Postman, Databus} from "../pages";
import RequestHeaders from "@/components/http/RequestHeaders.vue";
import MonacoEditor from "@/components/http/MonacoEditor.vue";
import Produce from "@/components/bus/Produce.vue";
import Consume from "@/components/bus/Consume.vue";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";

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
            },
            {
                path: 'data-bus',
                name: 'databus',
                component: Databus,
                children: [
                    {
                        path: 'produce',
                        name: 'produce',
                        component: Produce,
                    },
                    {
                        path: 'consume',
                        name: 'consume',
                        component: Consume,
                    },
                ]
            }
        ]
    },
];

const router = createRouter({
    history: createWebHashHistory(import.meta.env.BASE_URL),
    routes,
});


export default router;
