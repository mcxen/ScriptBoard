(function (metrix) {
  const sources = metrix.sources = Object.create(null);
  return function install(configs) {
    const controllers = configs.map(function (cfg) {
      let flight = null, timer = null, offline = false, started = false;
      const source = sources[cfg.name] = {
        name: cfg.name, credential: cfg.credential, data: null, fetchedAt: 0,
        cached: false, stale: false, loading: true, refreshing: false, error: null,
        refresh: options => refresh(!!(options && options.force), true)
      };
      if (cfg.credential) {
        source.login = async function () {
          if (!cfg.sync || offline) return false;
          try {
            await metrix.credentials.login(cfg.credential);
            return refresh(true, true);
          } catch (_) {
            source.error = {kind: 'auth', message: 'Login failed', status: 0};
            metrix.invalidate();
            return false;
          }
        };
      }
      function clearData() {
        source.data = null;
        source.fetchedAt = 0;
        source.cached = source.stale = false;
      }
      function failed(error) {
        source.error = error;
        if (!cfg.keep) clearData();
        source.stale = !!source.fetchedAt;
      }
      function sync() {
        if (!cfg.sync) return;
        const state = cfg.sync();
        if (!state) return;
        // The host has canceled the old request. Its settlement must not
        // clear the new pending flag or restart its timer.
        if (timer !== null) clearTimeout(timer);
        timer = flight = null;
        offline = state.offline;
        started = false;
        source.error = null;
        if (state.changed) {
          clearData();
          if (state.at) {
            source.data = state.data;
            source.fetchedAt = state.at;
            source.cached = true;
            source.stale = !fresh();
          }
        }
        source.refreshing = false;
        source.loading = !offline && !source.fetchedAt;
        if (offline) failed({kind: 'offline', message: 'Offline', status: 0});
        else if (state.signedOut) {
          source.loading = false;
          failed({kind: 'auth', message: 'Authentication required', status: 0});
        }
        return state.accountChanged && !offline && !state.signedOut;
      }
      function fresh() {
        return source.fetchedAt > 0 && Date.now() - source.fetchedAt < cfg.ttl;
      }
      function schedule() {
        if (cfg.period && timer === null && !offline) {
          timer = setTimeout(function () {
            timer = null;
            if (cfg.active()) refresh(true, false);
            else schedule();
          }, cfg.period);
        }
      }
      function refresh(force, manual) {
        sync();
        if (!cfg.request || offline) return Promise.resolve(false);
        if (flight) return flight;
        started = true;
        if (!force && fresh() && !source.error) {
          schedule();
          return Promise.resolve(true);
        }
        if (timer !== null) clearTimeout(timer);
        timer = null;
        source.loading = !source.fetchedAt;
        source.refreshing = !source.loading;
        source.error = null;
        const job = cfg.request(manual).catch(function () {
          return {error: {kind: 'runtime', message: 'Source request failed', status: 0}};
        }).then(function (result) {
          if (flight !== job) return false;
          flight = null;
          source.loading = source.refreshing = false;
          if (result.rebound) clearData();
          if (result.error) failed(result.error);
          else if (!result.canceled) {
            source.data = result.data;
            source.fetchedAt = result.at;
            source.stale = source.cached = false;
          }
          schedule();
          metrix.invalidate();
          return !result.error && !result.canceled;
        });
        flight = job;
        metrix.invalidate();
        return job;
      }
      return function run(env) {
        const accountChanged = sync();
        if (!env) {
          if (accountChanged) refresh(false, false);
          return;
        }
        // An explicit source interval owns the cadence, independent of the
        // bar's host tick. Manual refresh always bypasses the TTL.
        if (env.manual || !started || !cfg.period) return refresh(env.manual, env.manual);
        return flight;
      };
    });
    return function runSources(env) {
      const work = controllers.map(run => run(env));
      if (!env) return;
      if (typeof this.scheduled === 'function') work.push(this.scheduled(env));
      return Promise.all(work);
    };
  };
})($metrix)
