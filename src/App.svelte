<script lang="ts">
  import { onMount } from "svelte";
  import { iso, shift, pretty, info, type Task, type Data } from "./model";
  let collapsed = false;
  let saved = JSON.parse(localStorage.everyData || "null");
  let data: Data = saved?.data || {
    Tasks: [],
    Topic: "",
    Private: true,
    Clock: "09:00",
    Version: 0,
  };
  let dirty = !!saved?.dirty,
    ready = !!saved,
    code = localStorage.everyKey || "",
    status = "",
    busy = false,
    changes = 0;
  let today = iso(),
    tab = "Today",
    q = "",
    panel = "",
    draft: Task,
    original = "",
    back = today,
    topic = "",
    clock = "",
    privacy = true;
  let sheet: HTMLDialogElement,
    undo = "",
    notice = "",
    timer: number,
    slide = "",
    start = 0;
  const norm = (s: string) => s.trim().toLowerCase();
  const find = (name: string) =>
    data.Tasks.find((t) => norm(t.Name) === norm(name));
  function cache() {
    localStorage.everyData = JSON.stringify({ data, dirty });
  }
  async function sync() {
    if (!code || busy) return;
    busy = true;
    const writing = dirty,
      rev = changes;
    try {
      const r = await fetch("/api", {
        method: writing ? "PUT" : "GET",
        headers: { Authorization: "Bearer " + code },
        body: writing ? JSON.stringify(data) : undefined,
        signal: AbortSignal.timeout(15000),
      });
      if (r.status === 409 && writing && rev === changes) {
        const remote = await fetch("/api", {
          headers: { Authorization: "Bearer " + code },
        });
        if (remote.ok) {
          const current = await remote.json();
          if (
            JSON.stringify({ ...current, Version: data.Version }) ===
            JSON.stringify(data)
          ) {
            data = current;
            dirty = false;
            cache();
            status = "";
            return;
          }
        }
      }
      if (!r.ok) {
        status =
          r.status === 401
            ? "Check your access code"
            : r.status === 409
              ? "Sync conflict. Export local data in Settings before reloading server data."
              : "Server rejected update";
        return;
      }
      const result = await r.json();
      if (rev === changes) {
        data = result;
        dirty = false;
      } else if (writing) data.Version = result.Version;
      localStorage.everyKey = code;
      ready = true;
      cache();
      status = "";
    } catch {
      status = dirty ? "Saved on this phone · Sync pending" : "Offline";
    } finally {
      busy = false;
      if (rev !== changes) sync();
    }
  }
  function save() {
    dirty = true;
    changes++;
    data = { ...data };
    cache();
    sync();
  }
  function remember() {
    undo = JSON.stringify(data.Tasks);
    notice = "";
    slide = "";
  }
  function log(name: string, d = today) {
    name = name.trim();
    if (!name || !d || d > today) return;
    let t = find(name);
    if (t?.Days.includes(d)) {
      edit(t);
      return;
    }
    remember();
    if (!t) {
      t = {
        Name: name,
        Days: [],
        Mode: "auto",
        Advance: 0,
        Interval: 7,
        Snooze: "",
        Paused: false,
      };
      data.Tasks.push(t);
    }
    t.Days.push(d);
    t.Days.sort();
    t.Snooze = "";
    q = "";
    sheet.close();
    if (document.activeElement instanceof HTMLElement)
      document.activeElement.blur();
    save();
    notice = "Logged " + t.Name;
    clearTimeout(timer);
    timer = window.setTimeout(() => (notice = ""), 5000);
  }
  function show(p: string) {
    panel = p;
    sheet.showModal();
  }
  function edit(t: Task) {
    draft = structuredClone(t);
    original = t.Name;
    back = today;
    show("Task");
  }
  function commit() {
    draft.Name = draft.Name.trim();
    if (!draft.Name) return;
    const other = find(draft.Name);
    if (other && other.Name !== original) {
      if (!confirm("Merge into " + other.Name + " and keep its schedule?"))
        return;
      other.Days = [...new Set([...other.Days, ...draft.Days])].sort();
      data.Tasks = data.Tasks.filter((t) => t.Name !== original);
    } else
      data.Tasks = data.Tasks.map((t) => (t.Name === original ? draft : t));
    notice = "";
    sheet.close();
    save();
  }
  function settings() {
    clock = data.Clock;
    topic = data.Topic;
    privacy = data.Private;
    show("Settings");
  }
  function snooze(t: Task) {
    remember();
    t.Snooze = shift(today, 1);
    save();
  }
  function refresh() {
    today = iso();
    if (!document.hidden) sync();
  }
  onMount(() => {
    if (code) sync();
    const interval = setInterval(refresh, 60000);
    return () => clearInterval(interval);
  });
  $: query = norm(q);
  $: rows = data.Tasks.filter((t) => norm(t.Name).includes(query))
    .map((t) => ({ t, ...info(t, today) }))
    .sort((a, b) => a.days - b.days || a.t.Name.localeCompare(b.t.Name));
  $: groups =
    query || tab === "All" ? [""] : ["Overdue", "Due today", "Coming up"];
  $: count = rows.filter((r) => r.group).length;
  $: history = data.Tasks.flatMap((t) => t.Days.map((d) => ({ t, d }))).sort(
    (a, b) => b.d.localeCompare(a.d),
  );
  const icons: Record<string, string> = {
    Today: "M4 5h16v16H4z M4 10h16 M8 3v4 M16 3v4 M8 15l3 3 5-5",
    All: "M9 6h12M9 12h12M9 18h12M3 6h1M3 12h1M3 18h1",
    History: "M3 11a9 9 0 1 1 2 7M3 5v6h6M12 7v6l4 2",
  };
</script>

<svelte:window on:online={refresh} />
<svelte:document on:visibilitychange={refresh} />
{#if !ready}
  <form class="login" on:submit|preventDefault={sync}>
    <img src="/icon.png" width="76" alt="" />
    <h1>Every</h1>
    <p>Connect to your home server</p>
    <input
      aria-label="Access code"
      placeholder="Access code"
      type="password"
      bind:value={code}
      required
    /><button class="primary">Connect</button>
    <p>{status}</p>
  </form>
{:else}
  <div class="phone">
    <header>
      <strong>{collapsed ? (query ? "Search" : tab) : "Every"}</strong><button
        aria-label="Settings"
        on:click={settings}
      >
        <svg viewBox="0 0 24 24">
          <circle cx="12" cy="12" r="10" /><path
            d="M7 12h.2m4.8 0h.2m4.8 0h.2"
            stroke-width="3"
          />
        </svg>
      </button>
    </header>
    <main on:scroll={(e) => (collapsed = e.currentTarget.scrollTop > 52)}>
      <h1>{query ? "Search" : tab}</h1>
      {#if status}<small role="status">{status}</small>{/if}
      {#if tab === "History" && !query}
        {#each history as item, i}
          {#if history[i - 1]?.d !== item.d}<h3>
              {item.d === today ? "Today" : pretty(item.d)}
            </h3>{/if}
          <button class="record" on:click={() => edit(item.t)}>
            <span>✓</span>{item.t.Name}
          </button>
        {:else}<section>
            <h2>No activity yet</h2>
            Your completed tasks will appear here.
          </section>{/each}
      {:else}
        {#if !query && tab === "Today"}<small>
            {new Date(today + "T12:00").toLocaleDateString("en-GB", {
              weekday: "long",
              day: "numeric",
              month: "long",
            })}
          </small>{/if}
        {#each groups as group}
          {@const list = rows.filter(
            (r) => query || tab === "All" || r.group === group,
          )}
          {#if list.length}
            {#if group}<h3 class:red={group === "Overdue"}>
                {group} · {list.length}
              </h3>{/if}
            <article>
              {#each list as r}
                <div
                  class="wrap"
                  on:touchstart={(e) => (start = e.touches[0].clientX)}
                  on:touchend={(e) => {
                    const delta = e.changedTouches[0].clientX - start;
                    if (Math.abs(delta) > 45) slide = delta < 0 ? r.t.Name : "";
                  }}
                  role="group"
                >
                  {#if slide === r.t.Name}<button
                      class="later"
                      on:click={() => snooze(r.t)}
                    >
                      Tomorrow
                    </button>{/if}
                  <div class="row" class:shifted={slide === r.t.Name}>
                    <button
                      class="circle"
                      class:done={r.last === today}
                      aria-label={"Log " + r.t.Name}
                      on:click={() => log(r.t.Name)}
                    >
                      <i>{r.last === today ? "✓" : ""}</i>
                    </button>
                    <button class="name" on:click={() => edit(r.t)}>
                      {r.t.Name}<small class:red={r.group === "Overdue"}>
                        {r.last === today ? "Done today · " : ""}{r.text}
                      </small>
                    </button>
                    <button
                      aria-label={"Edit " + r.t.Name}
                      on:click={() => edit(r.t)}
                    >
                      ⓘ
                    </button>
                  </div>
                </div>
              {/each}
            </article>
          {/if}
        {/each}
        {#if query && !rows.some((r) => norm(r.t.Name) === query)}<button
            class="record"
            on:click={() => log(q)}
          >
            ＋ Log “{q.trim()}”
          </button>
        {:else if !query && (!data.Tasks.length || (tab === "Today" && !count))}
          <section>
            <svg viewBox="0 0 24 24">
              <circle cx="12" cy="12" r="10" /><path d="m7 12 3 3 7-7" />
            </svg>
            <h2>
              {data.Tasks.length ? "All caught up" : "Log your first task"}
            </h2>
            {data.Tasks.length
              ? "Nothing needs your attention today."
              : "Type something you’ve done below. Every learns your routine after three separate days."}
          </section>
        {/if}
        {#if tab === "Today" && !query && history.length}<h3>Last logged</h3>
          <article>
            {#each [...rows]
              .sort((a, b) => b.last.localeCompare(a.last))
              .slice(0, 4) as r}<button
                class="record"
                on:click={() => edit(r.t)}
              >
                {r.t.Name}<small>
                  {r.last === today ? "Today" : pretty(r.last)}
                </small>
              </button>{/each}
          </article>{/if}
      {/if}
    </main>
    <footer>
      {#if notice}<aside>
          {notice}<button
            on:click={() => {
              data.Tasks = JSON.parse(undo);
              notice = "";
              save();
            }}
          >
            Undo
          </button>
        </aside>{/if}
      <form on:submit|preventDefault={() => log(q)}>
        <input
          aria-label="Find or log a task"
          placeholder="Find or log a task"
          type="search"
          on:input={() => document.querySelector("main")?.scrollTo(0, 0)}
          maxlength="90"
          bind:value={q}
          enterkeyhint="done"
        /><button class="send" aria-label="Log task" disabled={!query}>
          ↑
        </button>
      </form>
      <nav>
        {#each Object.keys(icons) as label}<button
            class:active={tab === label}
            on:click={() => {
              document.querySelector("main")?.scrollTo(0, 0);
              tab = label;
              q = "";
              slide = "";
            }}
          >
            <svg viewBox="0 0 24 24"><path d={icons[label]} /></svg>{label}
          </button>{/each}
      </nav>
    </footer>
  </div>
{/if}
<dialog bind:this={sheet}>
  {#if panel === "Settings"}
    <form
      on:submit|preventDefault={() => {
        data.Topic = topic.trim();
        data.Clock = clock;
        data.Private = privacy;
        save();
        sheet.close();
      }}
    >
      <header>
        <button type="button" on:click={() => sheet.close()}>
          Cancel
        </button><strong>Settings</strong><button>Save</button>
      </header>
      <h3>Daily digest</h3>
      <article>
        <label>Time<input type="time" required bind:value={clock} /></label>
        <label>
          ntfy.sh topic<input
            placeholder="Off"
            maxlength="64"
            pattern="[a-zA-Z0-9_\-]+"
            bind:value={topic}
          />
        </label>
        <label>
          Hide task names<input type="checkbox" bind:checked={privacy} />
        </label>
      </article>
      <p>
        Subscribe to the same unique, random topic in ntfy. Anyone who knows an
        unprotected topic can read it. Leave blank to disable. Uses the server’s
        time zone.
      </p>
      <a
        download="every.json"
        href={"data:application/json;charset=utf-8," +
          encodeURIComponent(JSON.stringify(data, null, 2))}
      >
        Export backup
      </a>
      {#if status.startsWith("Sync conflict")}<button
          type="button"
          on:click={() => {
            if (confirm("Discard unsynced changes?")) {
              dirty = false;
              sync();
              sheet.close();
            }
          }}
        >
          Reload server data
        </button>{/if}
    </form>
  {:else if draft}
    <form on:submit|preventDefault={commit}>
      <header>
        <button type="button" on:click={() => sheet.close()}>
          Cancel
        </button><strong>Task</strong><button>Save</button>
      </header>
      <article>
        <label>
          Name<input required maxlength="90" bind:value={draft.Name} />
        </label>
        <label>
          Schedule<select bind:value={draft.Mode}>
            <option value="auto">Automatic</option><option value="fixed">
              Fixed
            </option><option value="track">Track only</option>
          </select>
        </label>
        {#if draft.Mode === "fixed"}<label>
            Interval in days<input
              type="number"
              min="1"
              max="36500"
              required
              bind:value={draft.Interval}
            />
          </label>{/if}
        {#if draft.Mode !== "track"}
          <label>
            Days before due<input
              type="number"
              min="0"
              max="36500"
              required
              bind:value={draft.Advance}
            />
          </label>
          <label>
            Snooze until<input type="date" bind:value={draft.Snooze} />
          </label>
          <label>
            Paused<input type="checkbox" bind:checked={draft.Paused} />
          </label>
        {/if}
      </article>
      <p>{info(draft, today).text} · Last done {pretty(draft.Days.at(-1)!)}</p>
      <h3>Completion dates</h3>
      <article>
        <label>
          <input
            aria-label="Completion date"
            type="date"
            max={today}
            bind:value={back}
          /><button
            type="button"
            disabled={!back || back > today || draft.Days.includes(back)}
            on:click={() => {
              draft.Days = [...draft.Days, back].sort();
            }}
          >
            Add
          </button>
        </label>
        {#each [...draft.Days].reverse() as d}<label>
            {pretty(d)}<button
              type="button"
              disabled={draft.Days.length === 1}
              on:click={() => (draft.Days = draft.Days.filter((x) => x !== d))}
            >
              Remove
            </button>
          </label>{/each}
      </article>
      <button
        class="red"
        type="button"
        on:click={() => {
          if (confirm("Delete task and all completion dates?")) {
            data.Tasks = data.Tasks.filter((t) => t.Name !== original);
            notice = "";
            save();
            sheet.close();
          }
        }}
      >
        Delete task
      </button>
    </form>
  {/if}
</dialog>
