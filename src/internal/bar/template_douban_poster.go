package bar

func init() {
	builtinTemplates = append(builtinTemplates, doubanDailyPosterTemplate)
}

// DoubanDailyPosterBar is ScriptBoard's Douban Daily Poster menubar component:
// opens a Paper & Ink / Native Glass popover featuring a movie poster cover,
// Douban rating, quote, synopsis, category switcher (全部 / 高分 / 有趣 / 热门),
// random & previous/next poster switching, and a full detail drill-down page.
const DoubanDailyPosterBar = `<bar protocol-version="0"
     version="1.0.0"
     id="douban-daily-poster"
     title="豆瓣每日海报"
     category="life"
     icon="film"
     description="豆瓣每日电影海报：点击菜单栏查看电影封面、豆瓣评分与简介，支持在高分 Top250、冷门有趣佳片与热门口碑间随机推荐并自由切换海报。"
     homepage="https://movie.douban.com"
     refresh="30m"
     material="glass">
  <permissions>
    <network origin="https://m.douban.com" />
    <network origin="https://movie.douban.com" />
  </permissions>
  <inputs>
    <input name="pool" type="select" label="默认片单" default="all" help="切换默认推荐的电影分类：全部随机、豆瓣高分、冷门有趣或近期热门。">
      <option value="all" label="全部随机" />
      <option value="top" label="豆瓣高分 (Top250)" />
      <option value="fun" label="有趣 / 冷门佳片" />
      <option value="hot" label="近期热门 / 口碑" />
    </input>
  </inputs>
  <script><![CDATA[
    const UA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36";
    const POSTER_REFERER = "https://movie.douban.com/";
    const STORAGE_KEY = "douban_daily_poster_cache_v1";
    const FETCH_TIMEOUT_MS = 6000;
    const DETAIL_FAIL_BACKOFF_MS = 3 * 60 * 1000;
    const DOUBAN_TRAY_SVG = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 5H19.5"/><rect x="6.5" y="8.8" width="11" height="5.4" rx="1.1"/><path d="M9.2 14.4L10.4 18.8"/><path d="M14.8 14.4L13.6 18.8"/><path d="M3.5 19H20.5"/></svg>';

    const OFFLINE_SAMPLES = [
      {
        id: "1292052",
        title: "肖申克的救赎",
        originalTitle: "The Shawshank Redemption",
        rating: 9.7,
        ratingCount: 3371614,
        year: "1994",
        subtitle: "1994 / 美国 / 剧情 犯罪 / 弗兰克·德拉邦特",
        quote: "希望让人自由。",
        intro: "一场谋杀案使银行家安迪蒙冤入狱，谋杀妻子及其情人的指控将囚禁他终生。在肖申克监狱，他结识了精通狱中门道的瑞德，用近二十年的耐心与智慧为自己凿出一条通往自由的路。",
        cover: "https://img3.doubanio.com/view/photo/m_ratio_poster/public/p2936346968.jpg",
        url: "https://movie.douban.com/subject/1292052/",
        honor: "豆瓣电影Top250 #1",
        pool: "top",
        directors: ["弗兰克·德拉邦特"],
        actors: ["蒂姆·罗宾斯", "摩根·弗里曼", "鲍勃·冈顿"],
        genres: ["剧情", "犯罪"],
        countries: ["美国"],
        durations: ["142分钟"]
      },
      {
        id: "5294851",
        title: "控方证人",
        originalTitle: "Witness for the Prosecution",
        rating: 9.4,
        ratingCount: 113191,
        year: "1982",
        subtitle: "1982 / 美国 英国 / 剧情 悬疑 犯罪 / 艾伦·吉布森",
        quote: "层层反转的法庭推理经典。",
        intro: "富有的寡妇惨遭谋杀，生前修改遗嘱将巨额遗产留给了年轻男子伦纳德。伦敦名律师罗巴茨爵士决定为其辩护，却在法庭上接连遭遇意想不到的证词反转。",
        cover: "https://img2.doubanio.com/view/photo/m_ratio_poster/public/p2367853261.jpg",
        url: "https://movie.douban.com/subject/5294851/",
        honor: "高分反转电影榜",
        pool: "fun",
        directors: ["艾伦·吉布森"],
        actors: ["拉尔夫·理查德森", "黛博拉·蔻儿", "博·布里吉斯"],
        genres: ["剧情", "悬疑", "犯罪"],
        countries: ["美国", "英国"],
        durations: ["100分钟"]
      },
      {
        id: "25662329",
        title: "疯狂动物城",
        originalTitle: "Zootopia",
        rating: 9.3,
        ratingCount: 2375125,
        year: "2016",
        subtitle: "2016 / 美国 / 喜剧 动画 冒险 / 拜伦·霍华德",
        quote: "迪士尼给我们营造的乌托邦就是这样，永远善良勇敢，永远出乎意料。",
        intro: "故事发生在一个所有哺乳类动物和谐共存的美好世界中，怀揣警察梦的兔子朱迪与狡黠的狐狸尼克意外组队，联手侦破一桩撼动整个动物城的失踪大案。",
        cover: "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p2924128964.jpg",
        url: "https://movie.douban.com/subject/25662329/",
        honor: "豆瓣电影Top250 #14",
        pool: "fun",
        directors: ["拜伦·霍华德", "瑞奇·摩尔"],
        actors: ["金妮弗·古德温", "杰森·贝特曼"],
        genres: ["喜剧", "动画", "冒险"],
        countries: ["美国"],
        durations: ["109分钟"]
      },
      {
        id: "38643086",
        title: "一切如你所见",
        originalTitle: "All That You See",
        rating: 8.5,
        ratingCount: 39972,
        year: "2026",
        subtitle: "2026 / 美国 / 纪录片 犯罪 / 内森·菲尔德 兰斯·奥本海姆",
        quote: "一周口碑电影榜 #1",
        intro: "在入狱服刑前的最后 34 天里，血液检测公司 Theranos 创始人伊丽莎白·霍姆斯邀请摄制组走进自己的生活，记录镜头内外的真实与表演。",
        cover: "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p2936729175.jpg",
        url: "https://movie.douban.com/subject/38643086/",
        honor: "一周口碑电影榜 #1",
        pool: "hot",
        directors: ["内森·菲尔德", "兰斯·奥本海姆"],
        actors: ["伊丽莎白·霍姆斯", "内森·菲尔德"],
        genres: ["纪录片", "犯罪"],
        countries: ["美国"],
        durations: ["112分钟"]
      },
      {
        id: "37168181",
        title: "峡湾",
        originalTitle: "Fjord",
        rating: 8.0,
        ratingCount: 19106,
        year: "2026",
        subtitle: "2026 / 罗马尼亚 法国 挪威 / 剧情 惊悚 / 克里斯蒂安·蒙吉",
        quote: "近期热门高口碑新片",
        intro: "一对移居北欧峡湾小镇的夫妻，在看似宁静的社区生活中被卷入一场关于信任、偏见与家庭边界的隐秘风波。",
        cover: "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p2935830446.jpg",
        url: "https://movie.douban.com/subject/37168181/",
        honor: "近期热门",
        pool: "hot",
        directors: ["克里斯蒂安·蒙吉"],
        actors: ["塞巴斯蒂安·斯坦", "雷娜特·赖因斯夫"],
        genres: ["剧情", "惊悚"],
        countries: ["罗马尼亚", "法国", "挪威"],
        durations: ["124分钟"]
      },
      {
        id: "1291546",
        title: "霸王别姬",
        originalTitle: "Farewell My Concubine",
        rating: 9.6,
        ratingCount: 2498120,
        year: "1993",
        subtitle: "1993 / 中国香港 中国大陆 / 剧情 爱情 同性 / 陈凯歌",
        quote: "风华绝代。",
        intro: "段小楼与程蝶衣是一对打小一起长大的师兄弟，两人一个演生，一个饰旦，一向配合天衣无缝。跨越半个世纪的时代风云里，戏里戏外的命运交织令人唏嘘。",
        cover: "https://img3.doubanio.com/view/photo/m_ratio_poster/public/p2561716440.jpg",
        url: "https://movie.douban.com/subject/1291546/",
        honor: "豆瓣电影Top250 #2",
        pool: "top",
        directors: ["陈凯歌"],
        actors: ["张国荣", "张丰毅", "巩俐", "葛优"],
        genres: ["剧情", "爱情"],
        countries: ["中国香港", "中国大陆"],
        durations: ["171分钟"]
      }
    ];

    const nav = $ui.createNav("poster");

    let activePool = "all";
    let inputPoolApplied = "";
    let movies = [];
    let currentIndex = 0;
    let loading = false;
    let lastError = "";
    let usingSample = false;
    let detailCache = {};
    let detailLoading = {};
    let detailActive = 0;
    let detailFailedAt = {};
    let loadedStorage = false;
    let lastLang = "zh";
    let lastOffline = false;

    function isEN() { return lastLang === "en" || lastLang === "ja" || lastLang === "ru"; }
    function tr(zh, en) { return isEN() ? en : zh; }

    function todayKey() {
      const d = new Date();
      const m = d.getMonth() + 1;
      const day = d.getDate();
      return d.getFullYear() + "-" + (m < 10 ? "0" + m : "" + m) + "-" + (day < 10 ? "0" + day : "" + day);
    }

    function hashString(s) {
      let h = 2166136261;
      for (let i = 0; i < s.length; i++) {
        h ^= s.charCodeAt(i);
        h = (h * 16777619) >>> 0;
      }
      return h >>> 0;
    }

    function cleanText(s) {
      return String(s || "").replace(/\s+/g, " ").trim();
    }

    function truncateText(s, maxLen) {
      const str = cleanText(s);
      if (str.length <= maxLen) return str;
      return str.slice(0, maxLen) + "…";
    }

    function formatRatingCount(n) {
      const num = Number(n || 0);
      if (!num || num <= 0) return "";
      if (isEN()) {
        if (num >= 1000000) return (num / 1000000).toFixed(1) + "M votes";
        if (num >= 1000) return Math.round(num / 1000) + "K votes";
        return num + " votes";
      }
      if (num >= 10000) return (num / 10000).toFixed(1) + "万人评";
      return num + "人评";
    }

    function poolLabel(p) {
      if (p === "top") return tr("高分", "Top 250");
      if (p === "fun") return tr("有趣", "Hidden Gems");
      if (p === "hot") return tr("热门", "Trending");
      return tr("全部", "All");
    }

    function normalizeCoverURL(item) {
      const pic = item.pic || {};
      const cov = item.cover || {};
      const raw = pic.large || pic.normal || cov.url || item.cover_url || item.cover || "";
      if (typeof raw !== "string") return "";
      return raw.replace(/^http:\/\//i, "https://");
    }

    function extractQuote(item) {
      if (!item) return "";
      if (typeof item.description === "string" && item.description.trim()) {
        return cleanText(item.description);
      }
      if (typeof item.comment === "string" && item.comment.trim()) {
        return cleanText(item.comment);
      }
      if (item.comment && typeof item.comment === "object") {
        if (typeof item.comment.comment === "string" && item.comment.comment.trim()) {
          return cleanText(item.comment.comment);
        }
        if (typeof item.comment.content === "string" && item.comment.content.trim()) {
          return cleanText(item.comment.content);
        }
      }
      return "";
    }

    function normalizeMovie(item, pool) {
      if (!item || !item.id || !item.title) return null;
      const id = String(item.id);
      const ratingObj = item.rating || {};
      const score = Number(ratingObj.value || item.rate || 0);
      const count = Number(ratingObj.count || 0);
      const subtitle = cleanText(item.card_subtitle || item.info || "");
      const yearMatch = subtitle.match(/\b(19|20)\d{2}\b/);
      const year = String(item.year || (yearMatch ? yearMatch[0] : ""));
      let honor = "";
      if (Array.isArray(item.honor_infos) && item.honor_infos.length > 0) {
        const hi = item.honor_infos[0];
        if (hi && hi.title) {
          honor = hi.rank ? (hi.title + " #" + hi.rank) : hi.title;
        }
      }
      if (!honor) {
        if (pool === "top") honor = tr("豆瓣高分", "Douban Top");
        else if (pool === "fun") honor = tr("冷门有趣", "Hidden Gem");
        else if (pool === "hot") honor = tr("近期热门", "Trending");
      }
      const cover = normalizeCoverURL(item);
      if (!cover) return null;
      const webURL = "https://movie.douban.com/subject/" + id + "/";
      return {
        id: id,
        title: cleanText(item.title),
        originalTitle: cleanText(item.original_title || ""),
        rating: score,
        ratingCount: count,
        year: year,
        subtitle: subtitle,
        quote: extractQuote(item),
        intro: cleanText(typeof item.intro === "string" ? item.intro : ""),
        cover: cover,
        url: webURL,
        honor: honor,
        pool: pool
      };
    }

    function shuffleArray(arr) {
      const out = arr.slice();
      for (let i = out.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        const tmp = out[i];
        out[i] = out[j];
        out[j] = tmp;
      }
      return out;
    }

    function visibleList() {
      if (activePool === "all") return movies;
      const filtered = movies.filter(function (m) { return m.pool === activePool; });
      return filtered.length > 0 ? filtered : movies;
    }

    function currentMovie() {
      const list = visibleList();
      if (list.length === 0) return null;
      if (currentIndex < 0 || currentIndex >= list.length) {
        currentIndex = 0;
      }
      const base = list[currentIndex];
      const detail = detailCache[base.id];
      if (!detail) return base;
      return Object.assign({}, base, detail);
    }

    function loadCacheFromStorage() {
      if (loadedStorage) return;
      loadedStorage = true;
      try {
        const raw = $metrix.storage.get(STORAGE_KEY);
        if (!raw) return;
        const parsed = JSON.parse(raw);
        if (parsed && Array.isArray(parsed.movies) && parsed.movies.length > 0) {
          movies = parsed.movies;
          if (parsed.details && typeof parsed.details === "object") {
            detailCache = parsed.details;
          }
          const list = visibleList();
          if (list.length > 0) {
            currentIndex = hashString(todayKey() + ":" + activePool) % list.length;
          }
        }
      } catch (_) {}
    }

    function saveCacheToStorage() {
      if (usingSample || movies.length === 0) return;
      try {
        const trimmedDetails = {};
        const keys = Object.keys(detailCache).slice(-30);
        for (let i = 0; i < keys.length; i++) {
          trimmedDetails[keys[i]] = detailCache[keys[i]];
        }
        $metrix.storage.set(STORAGE_KEY, JSON.stringify({
          savedAt: Date.now(),
          movies: movies.slice(0, 60),
          details: trimmedDetails
        }));
      } catch (_) {}
    }

    async function fetchDoubanJSON(url, referer) {
      const opts = {
        headers: {
          "User-Agent": UA,
          "Referer": referer || "https://m.douban.com/movie/",
          "Accept": "application/json, text/plain, */*"
        }
      };
      // Cap each read below the host's own timeout: on a bad network a stalled
      // socket has to give up and fall back to the cached card, not keep the
      // panel spinning.
      if (typeof AbortSignal !== "undefined" && typeof AbortSignal.timeout === "function") {
        opts.signal = AbortSignal.timeout(FETCH_TIMEOUT_MS);
      }
      const res = await fetch(url, opts);
      if (!res.ok) {
        throw new Error("HTTP " + res.status);
      }
      return await res.json();
    }

    async function ensureMovieDetail(movie) {
      if (!movie || !movie.id || usingSample || lastOffline) return;
      const existing = detailCache[movie.id];
      if (existing && existing.intro) return;
      if (detailLoading[movie.id]) return;
      // One detail read at a time: pressing "next" on a slow network would
      // otherwise pile up a request per press, each finishing minutes later and
      // repainting the card for a movie the user has already scrolled past.
      if (detailActive >= 1) return;
      const failedAt = detailFailedAt[movie.id];
      if (failedAt && Date.now() - failedAt < DETAIL_FAIL_BACKOFF_MS) return;
      detailActive++;
      detailLoading[movie.id] = true;
      let merged = false;
      try {
        const url = "https://m.douban.com/rexxar/api/v2/movie/" + encodeURIComponent(movie.id);
        const j = await fetchDoubanJSON(url, "https://m.douban.com/movie/subject/" + movie.id + "/");
        if (j && j.id) {
          detailCache[movie.id] = {
            originalTitle: cleanText(j.original_title || movie.originalTitle || ""),
            intro: cleanText(j.intro || ""),
            year: String(j.year || movie.year || ""),
            directors: Array.isArray(j.directors) ? j.directors.map(function (d) { return d && d.name ? d.name : ""; }).filter(Boolean).slice(0, 3) : [],
            actors: Array.isArray(j.actors) ? j.actors.map(function (a) { return a && a.name ? a.name : ""; }).filter(Boolean).slice(0, 5) : [],
            genres: Array.isArray(j.genres) ? j.genres.slice(0, 4) : [],
            countries: Array.isArray(j.countries) ? j.countries.slice(0, 3) : [],
            durations: Array.isArray(j.durations) ? j.durations.slice(0, 2) : [],
            rating: (j.rating && j.rating.value) ? Number(j.rating.value) : movie.rating,
            ratingCount: (j.rating && j.rating.count) ? Number(j.rating.count) : movie.ratingCount
          };
          delete detailFailedAt[movie.id];
          merged = true;
          saveCacheToStorage();
        }
      } catch (_) {
        // Detail enrichment is best-effort; the card still shows quote & subtitle.
        detailFailedAt[movie.id] = Date.now();
      } finally {
        detailActive--;
        detailLoading[movie.id] = false;
        // Only a merge changes what the panel shows; an invalidate per failed
        // attempt was a repaint per request on a network that never answers.
        if (merged) $metrix.invalidate();
      }
    }

    async function fetchCatalog(forceRandom) {
      if (loading) return;
      loading = true;
      lastError = "";
      $metrix.invalidate();

      try {
        const topStart = Math.floor(Math.random() * 12) * 20;
        const funStart = Math.floor(Math.random() * 8) * 18;
        const funTag = Math.random() < 0.55 ? "%E5%86%B7%E9%97%A8%E4%BD%B3%E7%89%87" : "%E9%AB%98%E5%88%86,%E5%96%9C%E5%89%A7";

        const results = await Promise.all([
          fetchDoubanJSON("https://m.douban.com/rexxar/api/v2/subject_collection/movie_top250/items?start=" + topStart + "&count=18", "https://m.douban.com/movie/").catch(function () { return null; }),
          fetchDoubanJSON("https://m.douban.com/rexxar/api/v2/movie/recommend?refresh=0&start=" + funStart + "&count=18&selected_categories=%7B%7D&uncollect=false&tags=" + funTag, "https://movie.douban.com/explore").catch(function () { return null; }),
          fetchDoubanJSON("https://m.douban.com/rexxar/api/v2/subject_collection/movie_weekly_best/items?start=0&count=10", "https://m.douban.com/movie/").catch(function () { return null; }),
          fetchDoubanJSON("https://m.douban.com/rexxar/api/v2/subject_collection/movie_hot_gaia/items?start=0&count=18", "https://m.douban.com/movie/").catch(function () { return null; })
        ]);

        const seen = {};
        const topList = [];
        const funList = [];
        const hotList = [];

        function collect(resp, pool, target) {
          if (!resp) return;
          const arr = resp.subject_collection_items || resp.items || [];
          for (let i = 0; i < arr.length; i++) {
            const m = normalizeMovie(arr[i], pool);
            if (!m || seen[m.id]) continue;
            // Filter out unrated items unless in hot list
            if (pool !== "hot" && m.rating > 0 && m.rating < 7.5) continue;
            seen[m.id] = true;
            target.push(m);
          }
        }

        collect(results[0], "top", topList);
        collect(results[1], "fun", funList);
        collect(results[2], "fun", funList);
        collect(results[3], "hot", hotList);

        // Interleave top / fun / hot so "all" feels varied and lively
        const tShuf = shuffleArray(topList);
        const fShuf = shuffleArray(funList);
        const hShuf = shuffleArray(hotList);
        const merged = [];
        const maxN = Math.max(tShuf.length, fShuf.length, hShuf.length);
        for (let i = 0; i < maxN; i++) {
          if (i < tShuf.length) merged.push(tShuf[i]);
          if (i < fShuf.length) merged.push(fShuf[i]);
          if (i < hShuf.length) merged.push(hShuf[i]);
        }

        if (merged.length > 0) {
          movies = merged;
          usingSample = false;
          // The catalog came back: whatever failed to enrich before is worth
          // another try.
          detailFailedAt = {};
          const list = visibleList();
          if (forceRandom && list.length > 1) {
            currentIndex = Math.floor(Math.random() * list.length);
          } else if (list.length > 0) {
            currentIndex = hashString(todayKey() + ":" + activePool) % list.length;
          }
          saveCacheToStorage();
          const cur = currentMovie();
          if (cur) {
            await ensureMovieDetail(cur);
          }
        } else if (movies.length === 0) {
          lastError = tr("未能从豆瓣获取片单，请检查网络后重试", "Could not fetch movies from Douban");
        }
      } catch (e) {
        lastError = String(e && e.message ? e.message : e);
      } finally {
        loading = false;
        $metrix.invalidate();
      }
    }

    function stepPoster(delta) {
      const list = visibleList();
      if (list.length === 0) return;
      currentIndex = (currentIndex + delta + list.length) % list.length;
      $metrix.invalidate();
      const cur = currentMovie();
      if (cur) ensureMovieDetail(cur);
    }

    function pickRandomPoster() {
      const list = visibleList();
      if (list.length <= 1) return;
      let next = currentIndex;
      for (let tries = 0; tries < 6 && next === currentIndex; tries++) {
        next = Math.floor(Math.random() * list.length);
      }
      if (next === currentIndex) next = (currentIndex + 1) % list.length;
      currentIndex = next;
      $metrix.invalidate();
      const cur = currentMovie();
      if (cur) ensureMovieDetail(cur);
    }

    function switchPool(nextPool) {
      if (!nextPool || nextPool === activePool) return;
      activePool = nextPool;
      const list = visibleList();
      if (list.length > 0) {
        currentIndex = Math.floor(Math.random() * list.length);
      } else {
        currentIndex = 0;
      }
      $metrix.invalidate();
      const cur = currentMovie();
      if (cur) ensureMovieDetail(cur);
    }

    function compactMetaLine(m) {
      const parts = [];
      if (m.year) parts.push(m.year);
      if (Array.isArray(m.countries) && m.countries.length > 0) {
        parts.push(m.countries.slice(0, 2).join(" / "));
      }
      if (Array.isArray(m.genres) && m.genres.length > 0) {
        parts.push(m.genres.slice(0, 3).join(" · "));
      }
      if (parts.length > 0) return parts.join(" · ");
      if (m.subtitle) {
        const segs = m.subtitle.split("/").map(function (x) { return x.trim(); }).filter(Boolean);
        return segs.slice(0, 3).join(" · ");
      }
      return "";
    }

    function renderPosterPage() {
      const list = visibleList();
      const m = currentMovie();
      const countTag = list.length > 0 ? ((currentIndex + 1) + "/" + list.length) : "";
      const sub = usingSample ? tr("离线示例", "Offline sample") : (poolLabel(activePool) + (countTag ? " · " + countTag : ""));

      const children = [
        $ui.topBar({
          icon: "film",
          title: tr("豆瓣每日海报", "Douban Poster"),
          subtitle: sub,
          actions: [
            $ui.iconButton({
              icon: "shuffle",
              tooltip: tr("随机换一部", "Random pick"),
              onClick: function () { pickRandomPoster(); }
            }),
            $ui.iconButton({
              icon: "refresh-cw",
              tooltip: tr("刷新豆瓣片单", "Refresh catalog"),
              spin: loading,
              onClick: function () { fetchCatalog(true); }
            })
          ]
        }),
        h("Segmented", {
          value: activePool,
          options: [
            { value: "all", label: tr("全部", "All") },
            { value: "top", label: tr("高分", "Top") },
            { value: "fun", label: tr("有趣", "Gems") },
            { value: "hot", label: tr("热门", "Hot") }
          ],
          onChange: function (v) { switchPool(String(v)); }
        }),
        $ui.divider()
      ];

      if (lastError && !m) {
        children.push($ui.empty({
          icon: "film",
          title: tr("暂无法加载豆瓣片单", "Unable to load Douban catalog"),
          subtitle: lastError,
          actionLabel: tr("重试", "Retry"),
          onAction: function () { fetchCatalog(false); }
        }));
        return h("Column", { fillWidth: true, gap: 12 }, ...children);
      }

      if (!m) {
        children.push($ui.empty({
          icon: "film",
          title: loading ? tr("正在获取今日电影海报…", "Fetching today's poster…") : tr("暂无电影数据", "No movies yet"),
          subtitle: tr("来源：豆瓣电影 Top250 / 冷门佳片 / 近期热门", "Source: Douban Top 250 / Gems / Trending")
        }));
        return h("Column", { fillWidth: true, gap: 12 }, ...children);
      }

      if (lastError) {
        children.push($ui.staleError(lastError));
      }

      const scoreText = m.rating > 0 ? m.rating.toFixed(1) : "--";
      const votesText = formatRatingCount(m.ratingCount);
      const metaLine = compactMetaLine(m);
      const synopsis = m.intro || m.quote || m.subtitle || tr("点击查看豆瓣影片详情。", "Tap to inspect full movie details.");
      const loadingDetail = !!detailLoading[m.id] && !m.intro;

      // Editorial split: vertical poster cover (left) + rating & metadata (right)
      children.push(
        h("Row", { fillWidth: true, gap: 14, alignItems: "start" },
          h("Image", {
            key: "poster:" + m.id,
            src: m.cover,
            referer: POSTER_REFERER,
            width: 108,
            height: 156,
            radius: 10,
            fit: "cover",
            borderWidth: 1,
            borderColor: "borderSubtle",
            onClick: function () {
              ensureMovieDetail(m);
              nav.push("detail", { id: m.id });
            }
          }),
          h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 6 },
            h("Text", {
              fontSize: 15.5,
              fontWeight: 650,
              textColor: "text",
              maxLines: 2
            }, m.title),
            h("Row", { alignItems: "center", gap: 6 },
              h("Icon", { name: "star", fontSize: 15, textColor: "warning" }),
              h("Text", {
                fontSize: 30,
                fontWeight: 300,
                letterSpacing: -1.2,
                fontFeatures: "tnum",
                textColor: "warning"
              }, scoreText),
              votesText ? h("Text", {
                fontSize: 11,
                fontFeatures: "tnum",
                textColor: "textMuted",
                padding: [6, 0, 0, 0]
              }, votesText) : null
            ),
            metaLine ? h("Text", {
              fontSize: 11.5,
              textColor: "textMuted",
              maxLines: 2
            }, metaLine) : null,
            h("Row", { gap: 6, wrap: true },
              m.honor ? $ui.badge(m.honor, m.pool === "top" ? "warning" : (m.pool === "hot" ? "danger" : "accent")) : null
            ),
            m.quote ? h("Text", {
              fontSize: 11.5,
              textColor: "textFaint",
              maxLines: 2
            }, "「" + truncateText(m.quote, 46) + "」") : null
          )
        )
      );

      children.push($ui.divider());

      // Synopsis block
      children.push(
        h("Column", { fillWidth: true, gap: 4 },
          h("Row", { fillWidth: true, alignItems: "center" },
            h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted" }, tr("剧情简介", "Synopsis")),
            h("Spacer"),
            loadingDetail ? h("Text", { fontSize: 10.5, textColor: "textFaint" }, tr("加载完整简介…", "Loading…")) : null
          ),
          h("Text", {
            fontSize: 12,
            lineHeight: 18,
            textColor: "textMuted",
            maxLines: 4
          }, truncateText(synopsis, 130))
        )
      );

      children.push($ui.divider());

      // Bottom switcher bar: Prev / index / Next + Random + Detail
      children.push(
        h("Row", { fillWidth: true, alignItems: "center", gap: 4 },
          $ui.iconButton({
            icon: "chevron-left",
            tooltip: tr("上一张海报", "Previous poster"),
            onClick: function () { stepPoster(-1); }
          }),
          h("Text", {
            fontSize: 11.5,
            fontFeatures: "tnum",
            textColor: "textMuted",
            padding: [0, 4]
          }, countTag),
          $ui.iconButton({
            icon: "chevron-right",
            tooltip: tr("下一张海报", "Next poster"),
            onClick: function () { stepPoster(1); }
          }),
          h("Spacer"),
          h("Button", {
            variant: "ghost",
            fontSize: 11.5,
            padding: [4, 8],
            onClick: function () { pickRandomPoster(); }
          }, tr("换一张", "Shuffle")),
          h("Button", {
            variant: "soft",
            fontSize: 11.5,
            padding: [4, 10],
            onClick: function () {
              ensureMovieDetail(m);
              nav.push("detail", { id: m.id });
            }
          }, tr("详情", "Details"))
        )
      );

      return h("Column", { fillWidth: true, gap: 11 }, ...children);
    }

    function renderDetailPage() {
      const m = currentMovie();
      if (!m) {
        return {
          title: tr("影片详情", "Details"),
          backLabel: tr("返回", "Back"),
          body: $ui.empty({ icon: "film", title: tr("未找到影片", "Movie not found") })
        };
      }

      const scoreText = m.rating > 0 ? m.rating.toFixed(1) : "--";
      const votesText = formatRatingCount(m.ratingCount);
      const directors = Array.isArray(m.directors) && m.directors.length > 0 ? m.directors.join(" / ") : "";
      const actors = Array.isArray(m.actors) && m.actors.length > 0 ? m.actors.join(" / ") : "";
      const duration = Array.isArray(m.durations) && m.durations.length > 0 ? m.durations[0] : "";
      const genres = Array.isArray(m.genres) && m.genres.length > 0 ? m.genres.join(" / ") : "";
      const countries = Array.isArray(m.countries) && m.countries.length > 0 ? m.countries.join(" / ") : "";
      const fullIntro = m.intro || m.quote || m.subtitle || tr("暂无详细剧情简介。", "No synopsis available.");

      const rows = [];
      if (directors) rows.push({ label: tr("导演", "Director"), value: directors });
      if (actors) rows.push({ label: tr("主演", "Cast"), value: actors });
      if (countries || duration) {
        rows.push({
          label: tr("地区 / 片长", "Region / Runtime"),
          value: [countries, duration].filter(Boolean).join(" · ")
        });
      }
      if (genres) rows.push({ label: tr("类型", "Genres"), value: genres });
      if (rows.length === 0 && m.subtitle) {
        rows.push({ label: tr("信息", "Info"), value: m.subtitle });
      }

      const bodyItems = [
        h("Row", { fillWidth: true, gap: 14, alignItems: "center" },
          h("Image", {
            key: "detail:" + m.id,
            src: m.cover,
            referer: POSTER_REFERER,
            width: 96,
            height: 140,
            radius: 10,
            fit: "cover",
            borderWidth: 1,
            borderColor: "borderSubtle"
          }),
          h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 6 },
            h("Text", { fontSize: 16, fontWeight: 650, textColor: "text", maxLines: 2 }, m.title),
            m.originalTitle && m.originalTitle !== m.title ? h("Text", { fontSize: 11.5, textColor: "textFaint", maxLines: 1 }, m.originalTitle) : null,
            h("Row", { alignItems: "center", gap: 6 },
              h("Icon", { name: "star", fontSize: 15, textColor: "warning" }),
              h("Text", { fontSize: 28, fontWeight: 300, letterSpacing: -1, fontFeatures: "tnum", textColor: "warning" }, scoreText),
              votesText ? h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", padding: [5, 0, 0, 0] }, votesText) : null
            ),
            h("Row", { gap: 6, wrap: true },
              m.honor ? $ui.badge(m.honor, m.pool === "top" ? "warning" : (m.pool === "hot" ? "danger" : "accent")) : null
            )
          )
        ),
        $ui.divider()
      ];

      if (rows.length > 0) {
        const kvNodes = rows.map(function (r) {
          return h("Row", { fillWidth: true, gap: 10, alignItems: "start" },
            h("Text", { width: 72, fontSize: 11.5, textColor: "textFaint" }, r.label),
            h("Text", { grow: 1, shrink: 1, minWidth: 0, fontSize: 11.5, textColor: "text", maxLines: 2 }, r.value)
          );
        });
        bodyItems.push(h("Column", { fillWidth: true, gap: 5 }, ...kvNodes));
        bodyItems.push($ui.divider());
      }

      bodyItems.push(
        h("Column", { fillWidth: true, gap: 5 },
          h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted" }, tr("完整简介", "Full Synopsis")),
          h("Scroll", { fillWidth: true, maxHeight: 150 },
            h("Text", { fontSize: 12, lineHeight: 19, textColor: "textMuted" }, fullIntro)
          )
        )
      );

      bodyItems.push($ui.divider());
      bodyItems.push(
        h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
          h("Button", {
            variant: "soft",
            fontSize: 11.5,
            padding: [5, 10],
            onClick: function () {
              pickRandomPoster();
              const next = currentMovie();
              if (next) nav.replace("detail", { id: next.id });
            }
          }, tr("随机下一部", "Next Random")),
          h("Spacer"),
          h("Button", {
            variant: "ghost",
            fontSize: 11.5,
            padding: [5, 10],
            onClick: function () { $metrix.openURL(m.url); }
          }, tr("在豆瓣打开 ↗", "Open Douban ↗"))
        )
      );

      return {
        title: m.title,
        subtitle: m.year || "",
        backLabel: tr("返回", "Back"),
        actions: [
          $ui.iconButton({
            icon: "external-link",
            tooltip: tr("在豆瓣打开", "Open on Douban"),
            onClick: function () { $metrix.openURL(m.url); }
          })
        ],
        body: bodyItems
      };
    }

    export default {
      async scheduled(env) {
        lastLang = (env && env.lang) || "zh";
        lastOffline = !!(env && env.offline);
        const inpPool = env && env.inputs && env.inputs.pool ? String(env.inputs.pool) : "all";
        if (inpPool && inpPool !== inputPoolApplied) {
          inputPoolApplied = inpPool;
          activePool = inpPool;
        }
        loadCacheFromStorage();
        if (lastOffline) {
          if (movies.length === 0) {
            movies = OFFLINE_SAMPLES.slice();
            usingSample = true;
            currentIndex = hashString(todayKey() + ":" + activePool) % movies.length;
          }
          $metrix.invalidate();
          return;
        }
        await fetchCatalog(false);
      },

      render(env) {
        lastLang = (env && env.lang) || "zh";
        lastOffline = !!(env && env.offline);
        const inpPool = env && env.inputs && env.inputs.pool ? String(env.inputs.pool) : "all";
        if (inpPool && inpPool !== inputPoolApplied) {
          inputPoolApplied = inpPool;
          activePool = inpPool;
        }
        loadCacheFromStorage();
        if (lastOffline && movies.length === 0) {
          movies = OFFLINE_SAMPLES.slice();
          usingSample = true;
          currentIndex = hashString(todayKey() + ":" + activePool) % movies.length;
        }

        const m = currentMovie();
        const trayTitle = m && m.rating > 0 ? ("★ " + m.rating.toFixed(1)) : tr("海报", "Film");
        const trayTip = m
          ? (m.title + (m.rating > 0 ? " · 豆瓣 " + m.rating.toFixed(1) : "") + (m.quote ? " — " + m.quote : ""))
          : tr("豆瓣每日海报", "Douban Daily Poster");

        return {
          tray: {
            title: trayTitle,
            icon: DOUBAN_TRAY_SVG,
            iconTemplate: true,
            tooltip: trayTip,
            menu: [
              { label: tr("随机换一部", "Random Movie"), action: function () { pickRandomPoster(); } },
              { label: tr("下一张海报", "Next Poster"), action: function () { stepPoster(1); } },
              { separator: true },
              { label: tr("刷新豆瓣片单", "Refresh Catalog"), action: function () { fetchCatalog(true); } }
            ]
          },
          panel: $ui.navStack(nav, {
            poster: function () { return renderPosterPage(); },
            detail: function () { return renderDetailPage(); }
          }, {
            preferredWidth: 336,
            preferredHeight: 464,
            stableSize: true,
            padding: [10, 16, 16, 16],
            gap: 11,
            safeArea: true
          })
        };
      }
    };
  ]]></script>
</bar>`

var doubanDailyPosterTemplate = Template{
	ID:               "douban-daily-poster",
	Name:             "Douban Daily Poster (Async Cover & Picks)",
	Style:            "Paper & Ink / Native Glass Poster Card",
	Category:         "life",
	Icon:             "film",
	Description:      "Daily Douban movie poster card showing real poster cover artwork, Douban rating, and synopsis, with category switching across Top 250, Hidden Gems, and Trending plus random & prev/next poster controls.",
	RecommendedWidth: 336,
	Tags:             []string{"douban", "movie", "poster", "image", "glass", "life"},
	Features:         []string{"material=\"glass\"", "Image (async remote + cache)", "$ui.topBar", "$ui.navStack", "Segmented", "random & pager switcher"},
	DesignNotes:      "Uses async cached remote <Image> with Douban Referer support, frameless Apple Native Glass surface, tabular rating readout in archival ochre, category switcher (All / Top250 / Gems / Hot), previous/next/random switching, and full synopsis drill-down.",
	Source:           DoubanDailyPosterBar,
}
