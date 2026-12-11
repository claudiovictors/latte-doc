(function () {
    'use strict';

    var links = document.querySelectorAll('.toc-link[data-target], .toc-drawer-link[data-target]');
    if (links.length) {
        function updateActiveToc() {
            var scrollPos = window.scrollY + 110;
            var activeId = null;
            links.forEach(function (link) {
                var target = document.getElementById(link.getAttribute('data-target'));
                if (target && target.offsetTop <= scrollPos) {
                    activeId = link.getAttribute('data-target');
                }
            });
            links.forEach(function (link) {
                link.classList.toggle('active', link.getAttribute('data-target') === activeId);
            });
        }

        window.addEventListener('scroll', updateActiveToc, { passive: true });
        updateActiveToc();
    }

    var fab = document.getElementById('toc-fab');
    var drawer = document.getElementById('toc-drawer');
    var overlay = document.getElementById('toc-drawer-overlay');
    var closeBtn = document.getElementById('toc-drawer-close');

    if (!fab || !drawer) return;

    function openTocDrawer() {
        drawer.classList.add('open');
        if (overlay) overlay.classList.add('active');
        document.body.style.overflow = 'hidden';
    }

    function closeTocDrawer() {
        drawer.classList.remove('open');
        if (overlay) overlay.classList.remove('active');
        document.body.style.overflow = '';
    }

    fab.addEventListener('click', openTocDrawer);
    if (closeBtn) closeBtn.addEventListener('click', closeTocDrawer);
    if (overlay) overlay.addEventListener('click', closeTocDrawer);

    document.querySelectorAll('.toc-drawer-link').forEach(function (link) {
        link.addEventListener('click', closeTocDrawer);
    });

    document.addEventListener('keydown', function (e) {
        if (e.key === 'Escape' && drawer.classList.contains('open')) {
            closeTocDrawer();
        }
    });
})();
