(function () {
    'use strict';

    /* ── Theme ──────────────────────────────────────── */
    const html = document.documentElement;
    const THEME_KEY = 'latte-theme';

    function applyTheme(theme) {
        html.setAttribute('data-theme', theme);
        try {
            localStorage.setItem(THEME_KEY, theme);
        } catch (_) {}
    }

    function toggleTheme() {
        const current = html.getAttribute('data-theme');
        applyTheme(current === 'dark' ? 'light' : 'dark');
    }

    function bindThemeButtons() {
        document.querySelectorAll('#theme-toggle, #theme-toggle-mobile').forEach(function (btn) {
            btn.addEventListener('click', toggleTheme);
        });
    }

    /* ── Header Scroll ──────────────────────────────── */
    function initHeaderScroll() {
        const header = document.getElementById('site-header');
        if (!header) return;
        window.addEventListener('scroll', function () {
            header.classList.toggle('scrolled', window.scrollY > 8);
        }, { passive: true });
    }

    /* ── Mobile Home Drawer ─────────────────────────── */
    function initMobileNav() {
        const btn = document.getElementById('mobile-menu-btn');
        const drawer = document.getElementById('mobile-nav-drawer');
        const overlay = document.getElementById('mobile-nav-overlay');
        const closeBtn = document.getElementById('mobile-nav-close');
        if (!btn || !drawer) return;

        function openDrawer() {
            drawer.classList.add('open');
            if (overlay) overlay.classList.add('active');
            document.body.style.overflow = 'hidden';
        }
        function closeDrawer() {
            drawer.classList.remove('open');
            if (overlay) overlay.classList.remove('active');
            document.body.style.overflow = '';
        }

        btn.addEventListener('click', openDrawer);
        if (closeBtn) closeBtn.addEventListener('click', closeDrawer);
        if (overlay) overlay.addEventListener('click', closeDrawer);
        document.addEventListener('keydown', function (e) {
            if (e.key === 'Escape') closeDrawer();
        });
    }

    /* ── Docs Mobile Sidebar ────────────────────────── */
    function initDocsSidebar() {
        const menuBtn = document.getElementById('docs-menu-btn');
        const sidebar = document.getElementById('docs-sidebar');
        const overlay = document.getElementById('sidebar-overlay');
        if (!menuBtn || !sidebar) return;

        function openSidebar() {
            sidebar.classList.add('open');
            if (overlay) overlay.classList.add('active');
            document.body.style.overflow = 'hidden';
        }
        function closeSidebar() {
            sidebar.classList.remove('open');
            if (overlay) overlay.classList.remove('active');
            document.body.style.overflow = '';
        }

        menuBtn.addEventListener('click', openSidebar);
        if (overlay) overlay.addEventListener('click', closeSidebar);
        document.addEventListener('keydown', function (e) {
            if (e.key === 'Escape') closeSidebar();
        });
    }

    /* ── Search Modal ───────────────────────────────── */
    function initSearch() {
        const overlay = document.getElementById('search-overlay');
        const input = document.getElementById('search-input');
        const results = document.getElementById('search-results');
        if (!overlay) return;

        function openSearch(e) {
            if (e) {
                e.preventDefault();
                e.stopPropagation();
            }
            overlay.classList.add('active');
            overlay.setAttribute('aria-hidden', 'false');
            document.body.style.overflow = 'hidden';
            setTimeout(function () {
                if (input) {
                    input.focus();
                    input.select();
                }
            }, 25);
        }

        function closeSearch() {
            overlay.classList.remove('active');
            overlay.setAttribute('aria-hidden', 'true');
            document.body.style.overflow = '';
            if (input) input.value = '';
            if (results) {
                results.innerHTML = '<p class="search-empty"><i class="bx bx-search-alt"></i> Digite para buscar na documentação...</p>';
            }
        }

        function isSearchOpen() {
            return overlay.classList.contains('active');
        }

        const homeTrigger = document.getElementById('search-trigger');
        if (homeTrigger) homeTrigger.addEventListener('click', openSearch);

        const docsTrigger = document.getElementById('docs-search-input');
        if (docsTrigger) {
            docsTrigger.setAttribute('readonly', 'readonly');
            docsTrigger.addEventListener('click', openSearch);
            docsTrigger.addEventListener('focus', openSearch);
        }

        overlay.addEventListener('click', function (e) {
            if (e.target === overlay) closeSearch();
        });

        const escBtn = document.getElementById('search-esc-btn');
        if (escBtn) escBtn.addEventListener('click', closeSearch);

        document.addEventListener('keydown', function (e) {
            const key = (e.key || '').toLowerCase();
            if ((e.ctrlKey || e.metaKey) && key === 'k') {
                e.preventDefault();
                e.stopPropagation();
                if (isSearchOpen()) closeSearch();
                else openSearch();
                return;
            }
            if (key === 'escape' && isSearchOpen()) {
                e.preventDefault();
                closeSearch();
            }
        }, true);

        if (!input || !results) return;

        let debounceTimer;
        input.addEventListener('input', function () {
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(function () {
                performSearch(input.value.trim());
            }, 180);
        });
    }

    async function performSearch(query) {
        const results = document.getElementById('search-results');
        if (!results) return;

        if (!query) {
            results.innerHTML = '<p class="search-empty"><i class="bx bx-search-alt"></i> Digite para buscar na documentação...</p>';
            return;
        }

        results.innerHTML = '<p class="search-empty"><i class="bx bx-loader-alt bx-spin"></i> Buscando...</p>';

        try {
            const res = await fetch('/search?q=' + encodeURIComponent(query));
            const data = await res.json();

            if (!data.results || data.results.length === 0) {
                results.innerHTML = '<p class="search-empty"><i class="bx bx-search-alt"></i> Nenhum resultado para "<strong>' + escHtml(query) + '</strong>"</p>';
                return;
            }

            results.innerHTML = data.results.map(function (item) {
                return (
                    '<a href="' + escHtml(item.url) + '" class="search-result-item">' +
                    '<div class="search-result-title"><i class="bx bx-file-blank"></i> ' + escHtml(item.title) + '</div>' +
                    '<div class="search-result-excerpt">' + escHtml(item.excerpt || '') + '</div>' +
                    '</a>'
                );
            }).join('');
        } catch (_) {
            results.innerHTML = '<p class="search-empty">Erro ao buscar. Tente novamente.</p>';
        }
    }

    function escHtml(str) {
        return String(str)
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;');
    }

    /* ── Copy Code Buttons ──────────────────────────── */
    function initCopyButtons() {
        document.querySelectorAll('.doc-body pre, .code-block-wrapper pre').forEach(function (pre) {
            if (pre.querySelector('.copy-code-btn')) return;

            const btn = document.createElement('button');
            btn.type = 'button';
            btn.className = 'copy-code-btn';
            btn.innerHTML = "<i class='bx bx-copy'></i> Copiar";
            btn.setAttribute('aria-label', 'Copiar código');

            pre.style.position = 'relative';
            pre.appendChild(btn);

            btn.addEventListener('click', function () {
                const code = pre.querySelector('code');
                if (!code) return;
                navigator.clipboard.writeText(code.innerText).then(function () {
                    btn.innerHTML = "<i class='bx bx-check'></i> Copiado";
                    btn.classList.add('copied');
                    setTimeout(function () {
                        btn.innerHTML = "<i class='bx bx-copy'></i> Copiar";
                        btn.classList.remove('copied');
                    }, 1800);
                });
            });
        });
    }

    /* ── Contributors GitHub Followers ──────────────── */
    function formatFollowers(n) {
        if (n >= 1000) {
            return (n / 1000).toFixed(1).replace(/\.0$/, '') + 'k';
        }
        return String(n);
    }

    function initContributorsFollowers() {
        const items = document.querySelectorAll('.contributor-followers[data-gh-user]');
        if (!items.length) return;

        const TTL = 60 * 60 * 1000;
        items.forEach(function (el) {
            const user = el.getAttribute('data-gh-user');
            const countEl = el.querySelector('.followers-count');
            if (!user || !countEl) return;

            const cacheKey = 'latte_gh_followers_' + user;
            try {
                const raw = localStorage.getItem(cacheKey);
                if (raw) {
                    const cached = JSON.parse(raw);
                    if (Date.now() - cached.ts < TTL && typeof cached.followers === 'number') {
                        countEl.textContent = formatFollowers(cached.followers);
                        return;
                    }
                }
            } catch (_) {}

            fetch('https://api.github.com/users/' + encodeURIComponent(user), {
                headers: { Accept: 'application/vnd.github+json' }
            })
                .then(function (r) {
                    if (!r.ok) throw new Error('status ' + r.status);
                    return r.json();
                })
                .then(function (data) {
                    if (typeof data.followers === 'number') {
                        countEl.textContent = formatFollowers(data.followers);
                        try {
                            localStorage.setItem(cacheKey, JSON.stringify({
                                followers: data.followers,
                                ts: Date.now()
                            }));
                        } catch (_) {}
                    }
                })
                .catch(function () {});
        });
    }

    /* ── Init ───────────────────────────────────────── */
    function init() {
        bindThemeButtons();
        initHeaderScroll();
        initMobileNav();
        initDocsSidebar();
        initSearch();
        initContributorsFollowers();

        if (document.readyState === 'complete') {
            initCopyButtons();
        } else {
            window.addEventListener('load', initCopyButtons);
        }
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();
