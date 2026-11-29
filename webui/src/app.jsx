import { Component } from '@geajs/core'
import store from './store.js'
import { Activity, Assessment, BackButton, Deviations, Overview, Plans, Portfolio, QueueView, Roadmap, TaskDetail } from './views.jsx'

const NAV = [
  ['portfolio', 'Portfolio'],
  ['overview', 'Overview'],
  ['queue', 'Queue'],
  ['roadmap', 'Roadmap'],
  ['assessment', 'Assessment'],
  ['deviations', 'Deviations'],
  ['activity', 'Activity'],
  ['plans', 'Plans & Prompts']
]

export default class App extends Component {
  template() {
    return (
      <div class="shell">
        <nav class="rail">
          <div class="brand">TRACKER</div>
          {NAV.map((entry) => (
            <button key={entry[0]} class={store.view === entry[0] ? 'active' : ''} click={() => store.select(entry[0])}>
              {entry[1]}
            </button>
          ))}
          <button click={() => store.reload()}>Refresh</button>
        </nav>
        <main class="scene">
          {!store.ready && <p>Loading…</p>}
          {store.ready && !store.error && store.history.length > 0 && <BackButton store={store} />}
          {store.error && <p class="bad">Error: <span>{store.error}</span></p>}
          {store.ready && !store.error && store.view === 'portfolio' && <Portfolio store={store} />}
          {store.ready && !store.error && store.view === 'overview' && <Overview store={store} />}
          {store.ready && !store.error && store.view === 'queue' && <QueueView store={store} />}
          {store.ready && !store.error && store.view === 'task' && <TaskDetail store={store} />}
          {store.ready && !store.error && store.view === 'roadmap' && <Roadmap store={store} />}
          {store.ready && !store.error && store.view === 'assessment' && <Assessment store={store} />}
          {store.ready && !store.error && store.view === 'deviations' && <Deviations store={store} />}
          {store.ready && !store.error && store.view === 'activity' && <Activity store={store} />}
          {store.ready && !store.error && store.view === 'plans' && <Plans store={store} />}
        </main>
      </div>
    )
  }
}
