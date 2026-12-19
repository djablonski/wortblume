import { createApp, reactive } from "https://unpkg.com/petite-vue?module";

const app = reactive({
    username: "",
    password: "",

    async login(){
        const data = await fetch(`http://localhost:8090/api/login`, {
            method: "POST",
            body: JSON.stringify({"username": this.username, "password": this.password})
        })
    }
})

createApp({app}).mount("#app");