// The disqus module's script: a content page's Disqus thread
// (#disqus_thread, templates/partials/disqus_hooks.html). Its embed loads
// when the visitor nears it (data-disqus-load="scroll") or on a click of
// its button ("click", [data-disqus-show]), with the item's identifier,
// address, title and the page's language. Disqus takes its colours from
// the page's when it loads: when the page's colour scheme changes
// (data-bs-theme on <html>, a theme's switch) the thread loads again.
(function () {
    'use strict';

    Kosatka.behaviors = Kosatka.behaviors || {};

    var loaded = false;

    // config - the thread's settings from the element's data- attributes,
    // as Disqus's disqus_config takes them.
    function config(el) {
        var d = el.dataset;
        return function () {
            this.page.url = d.disqusUrl || (location.origin + location.pathname);
            if (d.disqusIdentifier) {
                this.page.identifier = d.disqusIdentifier;
            }
            if (d.disqusTitle) {
                this.page.title = d.disqusTitle;
            }
            if (d.disqusLang) {
                this.language = d.disqusLang;
            }
        };
    }

    function load(el) {
        if (loaded) {
            return;
        }
        loaded = true;
        var button = el.querySelector('[data-disqus-show]');
        if (button) {
            button.remove();
        }
        window.disqus_config = config(el);
        var s = document.createElement('script');
        s.src = 'https://' + el.dataset.disqusShortname + '.disqus.com/embed.js';
        s.setAttribute('data-timestamp', String(+new Date()));
        s.async = true;
        (document.head || document.body).appendChild(s);
        watchScheme(el);
    }

    // watchScheme - the thread again in the page's new colours.
    function watchScheme(el) {
        if (!('MutationObserver' in window)) {
            return;
        }
        new MutationObserver(function () {
            if (window.DISQUS) {
                window.DISQUS.reset({reload: true, config: config(el)});
            }
        }).observe(document.documentElement, {attributes: true, attributeFilter: ['data-bs-theme']});
    }

    Kosatka.behaviors.disqusThread = {
        attach: function (context) {
            Kosatka.once('disqus-thread', '#disqus_thread[data-disqus-shortname]', context).forEach(function (el) {
                var button = el.querySelector('[data-disqus-show]');
                if (el.dataset.disqusLoad === 'click' && button) {
                    button.addEventListener('click', function () { load(el); });
                    return;
                }
                if (!('IntersectionObserver' in window)) {
                    load(el);
                    return;
                }
                var io = new IntersectionObserver(function (entries) {
                    if (entries.some(function (e) { return e.isIntersecting; })) {
                        io.disconnect();
                        load(el);
                    }
                }, {rootMargin: '600px 0px'});
                io.observe(el);
            });
        }
    };
})();
