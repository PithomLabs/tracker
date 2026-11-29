const STATUS_CLASS = {
  'verified': 'ok',
  'not-started': 'dim',
  'in-progress': 'acc',
  'implemented-unverified': 'warn',
  'blocked': 'bad',
  'deviation-review': 'bad'
}

function Badge({ status }) {
  return <span class={'badge ' + (STATUS_CLASS[status] || 'dim')}>{status}</span>
}

function depthOf(items, id) {
  const byId = {}
  items.forEach((i) => { byId[i.id] = i })
  let d = 0
  let cur = byId[id]
  while (cur && cur.parent_id) {
    d++
    cur = byId[cur.parent_id]
  }
  return d
}

function counts(assessment) {
  const c = {}
  ;(assessment ? assessment.items : []).forEach((i) => { c[i.status] = (c[i.status] || 0) + 1 })
  return c
}

function Picker(props) {
  const ps = props.store.projects()
  return (
    <p class="picker">
      {ps.map((p) => (
        <button key={p} class={props.store.project === p ? 'active' : ''} click={() => props.store.select(props.view, p)}>{p}</button>
      ))}
    </p>
  )
}

export function BackButton(props) {
  return (
    <p class="backrow"><button click={() => props.store.goBack()}>← Back to <span>{props.store.backLabel}</span></button></p>
  )
}

export function Portfolio(props) {
  const ps = props.store.projects()
  if (!ps.length) return <p>No projects configured.</p>
  return (
    <div>
      <h1>Portfolio overview</h1>
      {ps.map((p) => {
        const c = counts(props.store.assessments[p])
        const bl = (props.store.baselines[p] || [])[0]
        return (
          <div key={p} class="card">
            <h2><a click={() => props.store.select('overview', p)}>{p}</a></h2>
            <p>
              baseline {bl ? bl.version + ' (' + bl.status + ')' : 'none'} ·{' '}
              {props.store.assessments[p] ? Object.entries(c).map(([s, n]) => s + ': ' + n).join(' · ') : 'no assessment yet'}
            </p>
          </div>
        )
      })}
    </div>
  )
}

export function Overview(props) {
  const st = props.store.projStatus
  const qc = props.store.queueCounts
  return (
    <div>
      <h1>Project overview</h1>
      <Picker store={props.store} view="overview" />
      {!st && <p>No project selected.</p>}
      {st && (
        <div>
          <div class="sec">
            <h2>Governance</h2>
            <p>
              project <span>{st.project}</span> · baseline <span>{st.baseline_version || 'none'}</span> (<span>{st.baseline_status || 'none'}</span>) ·{' '}
              taxonomy <span>{st.taxonomy_version || 'none'}</span> · policy <span>{st.policy_version || 'none'}</span>
              {st.newest_baseline && st.newest_baseline !== st.baseline_version && <span> · newest <span>{st.newest_baseline}</span> (<span>{st.newest_status || 'none'}</span>)</span>}
            </p>
            <p>
              ledger #<span>{st.sequence}</span> · governance rev <span>{st.governance_revision}</span> ·{' '}
              assessment <span>{st.assessment_id || 'none'}</span> <span>{st.assessed_at || ''}</span>
            </p>
            <p>setup: <span>{st.setup}</span></p>
          </div>
          <div class="sec">
            <h2>Execution health</h2>
            {!qc && <p>No queue computed.</p>}
            {qc && <p>ready <span>{qc.ready}</span> · in progress <span>{qc.progress}</span> · waiting <span>{qc.waiting}</span> · accepted <span>{qc.accepted}</span> · total <span>{qc.total}</span></p>}
          </div>
          <div class="sec">
            <h2>Next available work</h2>
            {!props.store.queueTop.length && <p>No ready tasks.</p>}
            <ul>
              {props.store.queueTop.map((top) => (
                <li key={top.id}><a click={() => props.store.showTask(top.id)}>{top.id}</a> <span>{top.title}</span></li>
              ))}
            </ul>
          </div>
          <div class="sec">
            <h2>Needs attention</h2>
            {!props.store.attention.length && <p>Nothing needs attention.</p>}
            <ul>
              {props.store.attention.map((att, n) => (
                <li key={'att'+n}><span class="mono">{att.kind}</span> <a class={att.linkable ? '' : 'dead'} click={() => { if (att.linkable) props.store.showTask(att.id) }}>{att.id}</a> — <span>{att.reason}</span></li>
              ))}
            </ul>
          </div>
          <div class="sec">
            <h2>Blocked</h2>
            {!props.store.projectDeviations.length && <p>No blocked items or unmapped changes.</p>}
            <ul>
              {props.store.projectDeviations.map((r, n) => (
                <li key={r.project + r.id + r.detail}><span class="mono">{r.id}</span> <Badge status={r.status} /> <span>{r.detail}</span></li>
              ))}
            </ul>
          </div>
          <div class="sec">
            <h2>Repositories</h2>
            <table>
              <tbody>
                {props.store.projectRows.map((row) => (
                  <tr key={row.key}>
                    <td>{row.repo}</td><td class="mono"><span>{row.branch}</span>@<span>{row.head12}</span></td>
                    <td>{row.clean ? 'clean' : 'dirty'}</td><td class="mono">{row.inspected}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div class="sec">
            <h2>Recent history</h2>
            {!props.store.timeline.length && <p>No recorded history.</p>}
            <ul>
              {props.store.timeline.map((tl) => (
                <li key={'tl'+tl.sequence}><span class="mono">#<span>{tl.sequence}</span></span> <span>{tl.type}</span> <span>{tl.actor}</span> <span>{tl.time}</span><br /><span>{tl.summary}</span></li>
              ))}
            </ul>
          </div>
        </div>
      )}
    </div>
  )
}

export function QueueView(props) {
  return (
    <div>
      <h1>Work queue</h1>
      <Picker store={props.store} view="queue" />
      {!props.store.queueData && <p>No queue computed.</p>}
      {props.store.queueData && props.store.queueData.reason && <p>{props.store.queueData.reason}</p>}
      <h2>Ready</h2>
      {!props.store.queueReady.length && <p>No ready tasks.</p>}
      <ul>
        {props.store.queueReady.map((rd) => (
          <li key={rd.id}><a click={() => props.store.showTask(rd.id)}>{rd.id}</a> <span>{rd.title}</span> <span class="dim">[<span>{rd.classification}</span>]</span></li>
        ))}
      </ul>
      <h2>In progress</h2>
      {!props.store.queueProgress.length && <p>Nothing in progress.</p>}
      <ul>
        {props.store.queueProgress.map((pg) => (
          <li key={pg.id}><a click={() => props.store.showTask(pg.id)}>{pg.id}</a> <span>{pg.title}</span> <Badge status={pg.state} /></li>
        ))}
      </ul>
      <h2>Waiting</h2>
      {!props.store.queueWaiting.length && <p>Nothing waiting.</p>}
      <ul>
        {props.store.queueWaiting.map((wt) => (
          <li key={wt.id}><a click={() => props.store.showTask(wt.id)}>{wt.id}</a> <span>{wt.title}</span><br /><span class="dim">{(wt.reasons || []).join('; ')}</span></li>
        ))}
      </ul>
      <h2>Accepted</h2>
      {!props.store.queueAccepted.length && <p>Nothing accepted yet.</p>}
      <ul>
        {props.store.queueAccepted.map((ac) => (
          <li key={ac.id}><a click={() => props.store.showTask(ac.id)}>{ac.id}</a> <span>{ac.title}</span></li>
        ))}
      </ul>
    </div>
  )
}

export function TaskDetail(props) {
  const detail = props.store.taskDetail
  return (
    <div>
      <h1>Task detail</h1>
      {!detail && <p>Select a task from any linked ID.</p>}
      {detail && (
        <div>
          <h2 class="mono">{detail.item.id}</h2>
          <p>{detail.item.title}</p>
          <p><Badge status={detail.state} /></p>
          <ul>
            {(detail.item.criteria || []).map((crit, n) => (
              <li key={'c'+n}>{crit}</li>
            ))}
          </ul>
          <p>Direct: <span>{(detail.depends || []).join(', ') || 'none'}</span></p>
          <p>Transitive: <span>{(detail.transitive || []).join(', ') || 'none'}</span></p>
          <h2>Reports</h2>
          {!(detail.reports || []).length && <p>No reports filed.</p>}
          <ul>
            {(detail.reports || []).map((rep) => (
              <li key={rep.id}><span class="mono">{rep.kind}</span> <span>{rep.body || (rep.files || []).join(', ')}</span></li>
            ))}
          </ul>
          <h2>Tracker validation</h2>
          {!(detail.validations || []).length && <p>No Tracker-executed validation covers this task.</p>}
          <ul>
            {(detail.validations || []).map((vd, n) => (
              <li key={'val'+n}><span>{vd.name}</span> <span>{(vd.command || []).join(' ')}</span> <span>exit</span> <span>{vd.exit_code}</span> <span class="mono">{vd.digest || 'undigested'}</span></li>
            ))}
          </ul>
          <h2>Evidence</h2>
          <p>Observed files: <span>{(detail.observed_files || []).join(', ') || 'none'}</span></p>
          <p>Gaps: <span>{(detail.gaps || []).join('; ') || 'none'}</span></p>
          {(detail.blockers || []).length > 0 && <p>Blockers: <span>{detail.blockers.join('; ')}</span></p>}
          {(detail.proposals || []).length > 0 && <p>Open proposals: <span>{detail.proposals.join(' | ')}</span></p>}
          {(detail.deviations || []).length > 0 && <p>Deviations: <span>{detail.deviations.join('; ')}</span></p>}
          {(detail.stale_reports || []).length > 0 && <p>Stale reports: <span>{detail.stale_reports.join(', ')}</span></p>}
          <h2>Acceptance</h2>
          {!(detail.acceptances || []).length && <p>No owner acceptance recorded.</p>}
          <ul>
            {(detail.acceptances || []).map((acc, n) => (
              <li key={'acc'+n}><span>{acc.at}</span> <span>{acc.by}</span> <span>{acc.note || ''}</span></li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}

export function Roadmap(props) {
  const ps = props.store.projects()
  const items = props.store.baseline ? props.store.baseline.items : []
  return (
    <div>
      <h1>Roadmap explorer</h1>
      <p class="picker">
        {ps.map((p) => (
          <button key={p} class={props.store.project === p ? 'active' : ''} click={() => props.store.select('roadmap', p)}>{p}</button>
        ))}
      </p>
      {!props.store.baseline && <p>No baseline imported for this project.</p>}
      {props.store.baseline && <p>Baseline <span>{props.store.baseline.version}</span> (<span>{props.store.baseline.status}</span>) · <span>{items.length}</span> items · hierarchy and terms as supplied by the project.</p>}
      <ul class="tree">
        {items.map((i) => (
          <li key={i.id} style={'margin-left:' + depthOf(items, i.id) * 18 + 'px'}>
            <a class={i.role === 'section' ? 'dead' : ''} click={() => { if (i.role !== 'section') props.store.showTask(i.id) }}>{i.id}</a> <span>{i.title}</span> <span class="dim">[<span>{i.kind}</span>]</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function Assessment(props) {
  const ps = props.store.projects()
  const a = props.store.assessments[props.store.project]
  return (
    <div>
      <h1>Engineering assessment</h1>
      <p class="picker">
        {ps.map((p) => (
          <button key={p} class={props.store.project === p ? 'active' : ''} click={() => props.store.select('assessment', p)}>{p}</button>
        ))}
      </p>
      {!a && <p>No assessment yet — run: <span class="mono">tracker assess --project <span>{props.store.project}</span></span></p>}
      {a && <p>Assessment <span>{a.id}</span> · baseline <span>{a.baseline}</span> · <span>{a.created_at}</span> · evidence records: <span>{a.evidence ? a.evidence.length : 0}</span></p>}
      {a && (
        <table>
          <thead><tr><th>Item</th><th>Title</th><th>Status</th><th>Evidence</th><th>Gaps</th></tr></thead>
          <tbody>
            {a.items.map((i) => (
              <tr key={i.item_id}>
                <td><a click={() => props.store.showTask(i.item_id)}>{i.item_id}</a></td><td>{props.store.titles[i.item_id] || ''}</td>
                <td><Badge status={i.status} /></td>
                <td>{(i.evidence || []).length}</td><td>{(i.gaps || []).join('; ')}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}

export function Deviations(props) {
  return (
    <div>
      <h1>Scope deviations and risks</h1>
      {!props.store.deviationRows.length && <p>No blocked items, open scope proposals, or unmapped changes recorded. Absence of records is not proof of absence — see assessment freshness.</p>}
      <table>
        <thead><tr><th>Project</th><th>Item</th><th>Status</th><th>Detail</th></tr></thead>
        <tbody>
          {props.store.deviationRows.map((r) => (
            <tr key={r.project + r.id + r.detail}><td>{r.project}</td><td class="mono">{r.id}</td><td><Badge status={r.status} /></td><td>{r.detail}</td></tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function Activity(props) {
  return (
    <div>
      <h1>Coding-agent activity</h1>
      {!props.store.activity.length && <p>No agent sessions recorded.</p>}
      {props.store.activity.map((s) => (
        <div key={s.session.id} class="card">
          <h2 class="mono">{s.session.id}</h2>
          <p>agent <span>{s.session.agent}</span> · <span>{s.session.project}</span> · <a click={() => props.store.showTask(s.session.task)}>{s.session.task}</a> · <span>{s.session.created_at}</span></p>
          <ul>
            {s.reports.map((r) => (
              <li key={r.id}><span class="mono">{r.kind}</span> <span>{r.test_exit !== undefined && r.test_exit !== null ? '(exit ' + r.test_exit + ')' : ''}</span> <span>{r.body || (r.files || []).join(', ')}</span></li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  )
}

export function Plans(props) {
  return (
    <div>
      <h1>Plans and prompts</h1>
      {!props.store.prompts.length && <p>No prompts generated yet.</p>}
      <table>
        <thead><tr><th>ID</th><th>Project</th><th>Task</th><th>Created</th><th>Policy</th></tr></thead>
        <tbody>
          {props.store.prompts.map((p) => (
            <tr key={p.id}>
              <td><a click={() => props.store.showPrompt(p.id)}>{p.id}</a></td>
              <td>{p.project}</td><td class="mono">{p.task}</td><td>{p.created_at}</td><td>{p.policy}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {props.store.prompt && <pre class="prompt">{props.store.prompt.body}</pre>}
    </div>
  )
}
