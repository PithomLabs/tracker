import App from './app.jsx'
import store from './store.js'

await store.init()
new App().render(document.getElementById('app'))
