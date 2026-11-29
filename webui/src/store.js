import { Store } from '@geajs/core'

class DashboardStore extends Store {
  view = 'overview'
  project = ''
  selectedTask = ''
  history = []
  backLabel = ''
  ready = false
  error = ''
  discover = []
  baselines = {}
  baseline = null
  assessments = {}
  activity = []
  prompts = []
  prompt = null
  projectRows = []
  deviationRows = []
  titles = {}
  queueData = null
  queueReady = []
  queueProgress = []
  queueWaiting = []
  queueAccepted = []
  queueTop = []
  queueCounts = null
  projectDeviations = []
  attention = []
  projStatus = null
  taskDetail = null
  timeline = []

  cred() {
    let c = sessionStorage.getItem('tracker-cred')
    if (!c) {
      c = prompt('Tracker credential:') || ''
      sessionStorage.setItem('tracker-cred', c)
    }
    return c
  }

  async get(path) {
    const r = await fetch(path, { headers: { 'X-Tracker-Credential': this.cred() } })
    if (r.status === 401) {
      sessionStorage.removeItem('tracker-cred')
      throw new Error('invalid credential (reload and retry)')
    }
    if (!r.ok) {
      const e = await r.json().catch(() => ({}))
      throw new Error(e.error || r.statusText)
    }
    return r.json()
  }

  projects() {
    return [...new Set(this.discover.map((d) => d.project))].sort()
  }

  async init() {
    try {
      await this.reload()
    } catch (e) {
      this.error = String((e && e.message) || e)
    }
    this.ready = true
  }

  async reload() {
    this.error = ''
    this.discover = (await this.get('/v1/discover')) || []
    const ps = this.projects()
    if (!this.project && ps.length) this.project = ps[0]
    const baselines = {}
    const assessments = {}
    for (const p of ps) {
      try {
        baselines[p] = await this.get('/v1/baselines?project=' + encodeURIComponent(p))
      } catch {
        baselines[p] = []
      }
      // The assessment endpoint 400s on absent data by contract, and
      // Chrome logs that as a console error, so only ask when an
      // assessment exists. Status is the always-200 presence oracle;
      // no baseline implies no assessment without even asking.
      if (!((baselines[p] || []).length)) {
        assessments[p] = null
        continue
      }
      let assessed = true
      try {
        const pst = await this.get('/v1/status?project=' + encodeURIComponent(p))
        assessed = !!(pst && pst.assessment_id)
      } catch {
        assessed = true
      }
      if (!assessed) {
        assessments[p] = null
        continue
      }
      try {
        assessments[p] = await this.get('/v1/assessment?project=' + encodeURIComponent(p))
      } catch {
        assessments[p] = null
      }
    }
    this.baselines = baselines
    this.assessments = assessments
    this.activity = (await this.get('/v1/activity').catch(() => [])) || []
    this.prompts = (await this.get('/v1/prompts').catch(() => [])) || []
    this.updateRows()
    await this.loadBaseline()
    await this.loadProject()
  }

  async loadProject() {
    if (!this.project) {
      this.queueData = null
      this.projStatus = null
      this.timeline = []
      return
    }
    const p = encodeURIComponent(this.project)
    this.queueData = await this.get('/v1/queue?project=' + p).catch(() => null)
    this.projStatus = await this.get('/v1/status?project=' + p).catch(() => null)
    this.timeline = (await this.get('/v1/timeline?project=' + p + '&limit=30').catch(() => [])) || []
    const ready = []
    const prog = []
    const wait = []
    const acc = []
    const entries = (this.queueData && this.queueData.entries) || []
    for (const e of entries) {
      if (e.bucket === 'ready') ready.push(e)
      else if (e.bucket === 'in-progress') prog.push(e)
      else if (e.bucket === 'accepted') acc.push(e)
      else wait.push(e)
    }
    this.queueReady = ready
    this.queueProgress = prog
    this.queueWaiting = wait
    this.queueAccepted = acc
    const top = []
    for (let i = 0; i < ready.length && i < 5; i++) top.push(ready[i])
    this.queueTop = top
    const counts = { ready: ready.length, progress: prog.length, waiting: wait.length, accepted: acc.length }
    counts.total = counts.ready + counts.progress + counts.waiting + counts.accepted
    this.queueCounts = counts
    const devs = []
    for (const r of this.deviationRows) {
      if (r.project === this.project) devs.push(r)
    }
    this.projectDeviations = devs
    this.attention = this.buildAttention()
  }

  buildAttention() {
    const out = []
    const push = (kind, id, reason) => out.push({ kind: kind, id: id, reason: reason,
      linkable: kind === 'blocked' || kind === 'waiting' || kind === 'proposal' || kind === 'stale' })
    const bl = (this.baselines[this.project] || [])[0]
    const approvedSetup = this.projStatus && this.projStatus.setup === 'approved'
    if (!bl) push('setup', this.project, 'no baseline imported')
    else if (bl.status !== 'approved' && !approvedSetup) push('baseline', bl.version, 'baseline ' + bl.version + ' is ' + bl.status + ', nothing is actionable')
    else if (bl.status !== 'approved' && approvedSetup) push('baseline', bl.version, 'baseline ' + bl.version + ' proposed, awaiting owner review (queue runs on approved ' + ((this.queueData && this.queueData.baseline) || '') + ')')
    const entries = (this.queueData && this.queueData.entries) || []
    for (const e of entries) {
      if (e.bucket === 'waiting') {
        const kind = (e.blockers || []).length ? 'blocked' : (e.has_proposal ? 'proposal' : 'waiting')
        const rs = e.reasons || []
        for (let i = 0; i < rs.length; i++) push(kind, e.id, rs[i])
      }
      if (e.bucket === 'in-progress' && e.state === 'verified') push('acceptance', e.id, 'verified, awaiting owner acceptance')
    }
    const a = this.assessments[this.project]
    if (a) {
      for (const i of a.items || []) {
        if ((i.stale_reports || []).length) push('stale', i.item_id, i.stale_reports.length + ' report(s) predate an amendment')
      }
      for (const u of a.unmapped_changes || []) push('deviation', '(unmapped)', String(u))
    }
    return out
  }

  updateRows() {
    const rows = []
    const all = this.discover.slice()
    for (const d of all) {
      if (!this.project || d.project === this.project) {
        rows.push({ repo: d.repo, path: d.path, branch: d.branch, head12: (d.head || '').slice(0, 12), clean: d.clean, inspected: d.inspected_at, key: d.project + '/' + d.repo })
      }
    }
    this.projectRows = rows
    const dev = []
    for (const p of Object.keys(this.assessments)) {
      const a = this.assessments[p]
      if (!a) continue
      for (const i of a.items || []) {
        if (i.status === 'blocked' || i.status === 'deviation-review') {
          dev.push({ project: p, id: i.item_id, status: i.status, detail: (i.gaps || []).join('; ') })
        }
      }
      for (const u of a.unmapped_changes || []) {
        dev.push({ project: p, id: '(unmapped)', status: 'review', detail: u })
      }
    }
    this.deviationRows = dev
  }

  async loadBaseline() {
    const list = this.baselines[this.project] || []
    this.baseline = list.length
      ? await this.get('/v1/baseline?project=' + encodeURIComponent(this.project) + '&version=' + list[0].version).catch(() => null)
      : null
    const titles = {}
    if (this.baseline) {
      for (const i of this.baseline.items || []) titles[i.id] = i.title
    }
    this.titles = titles
  }

  pushHistory() {
    const cur = { view: this.view, project: this.project, selectedTask: this.selectedTask }
    const prev = this.history[this.history.length - 1]
    if (!prev || prev.view !== cur.view || prev.project !== cur.project || prev.selectedTask !== cur.selectedTask) {
      this.history = [...this.history.slice(-19), cur]
    }
    this.refreshBackLabel()
  }

  refreshBackLabel() {
    const names = { portfolio: 'Portfolio', overview: 'Overview', queue: 'Queue', task: 'Task', roadmap: 'Roadmap', assessment: 'Assessment', deviations: 'Deviations', activity: 'Activity', plans: 'Plans & Prompts' }
    const top = this.history[this.history.length - 1]
    this.backLabel = top ? (names[top.view] || top.view) : ''
  }

  async select(view, project) {
    const target = project || this.project
    if (view === this.view && target === this.project) return
    this.pushHistory()
    this.view = view
    if (project && project !== this.project) {
      this.project = project
      this.selectedTask = ''
      this.taskDetail = null
      this.updateRows()
      await this.loadBaseline()
      await this.loadProject()
    }
  }

  async loadTaskDetail(id) {
    this.taskDetail = null
    if (id && this.project) {
      this.taskDetail = await this.get('/v1/task?project=' + encodeURIComponent(this.project) + '&task=' + encodeURIComponent(id)).catch(() => null)
    }
  }

  async showTask(id) {
    if (id === this.selectedTask && this.view === 'task') return
    this.pushHistory()
    this.selectedTask = id
    this.view = 'task'
    await this.loadTaskDetail(id)
  }

  async goBack() {
    if (!this.history.length) return
    const loc = this.history[this.history.length - 1]
    this.history = this.history.slice(0, -1)
    this.refreshBackLabel()
    const projChanged = loc.project !== this.project
    this.view = loc.view
    this.project = loc.project || this.project
    this.selectedTask = loc.selectedTask || ''
    if (projChanged) {
      this.taskDetail = null
      this.updateRows()
      await this.loadBaseline()
      await this.loadProject()
    }
    if (loc.view === 'task' && loc.selectedTask) {
      await this.loadTaskDetail(loc.selectedTask)
    } else {
      this.taskDetail = null
    }
  }

  async showPrompt(id) {
    this.prompt = await this.get('/v1/prompt?id=' + encodeURIComponent(id))
  }
}

export default new DashboardStore()
