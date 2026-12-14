"use client"

import { ES, ES_PATTERNS } from "@/lib/i18n/es"
import * as React from "react"

export const HEART_LANG_KEY = "heart-language"
export type HeartLang = "es" | "en"

export function getHeartLang(): HeartLang {
    try {
        const v = window.localStorage.getItem(HEART_LANG_KEY)
        return v === "en" ? "en" : "es" // español por defecto
    }
    catch {
        return "es"
    }
}

export function setHeartLang(lang: HeartLang) {
    try {
        window.localStorage.setItem(HEART_LANG_KEY, lang)
    }
    catch {
    }
    window.location.reload()
}

function translateString(input: string): string | null {
    const trimmed = input.trim()
    if (!trimmed || trimmed.length > 300) return null
    let out: string | undefined = ES[trimmed]
    if (out === undefined) {
        for (const [re, fn] of ES_PATTERNS) {
            const m = trimmed.match(re)
            if (m) {
                out = fn(...m)
                break
            }
        }
    }
    if (out === undefined || out === trimmed) return null
    // conserva espacios iniciales/finales originales
    const lead = input.match(/^\s*/)?.[0] ?? ""
    const trail = input.match(/\s*$/)?.[0] ?? ""
    return lead + out + trail
}

const ATTRS = ["placeholder", "title", "aria-label", "alt"]
const SKIP_TAGS = new Set(["SCRIPT", "STYLE", "TEXTAREA", "CODE", "PRE", "NOSCRIPT"])

function translateNode(node: Node) {
    if (node.nodeType === Node.TEXT_NODE) {
        const parent = node.parentElement
        if (!parent || SKIP_TAGS.has(parent.tagName) || parent.closest("[data-no-translate]")) return
        const t = translateString(node.nodeValue ?? "")
        if (t !== null && t !== node.nodeValue) node.nodeValue = t
        return
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return
    const el = node as HTMLElement
    if (SKIP_TAGS.has(el.tagName) || el.closest("[data-no-translate]")) return
    for (const a of ATTRS) {
        const v = el.getAttribute(a)
        if (v) {
            const t = translateString(v)
            if (t !== null && t !== v) el.setAttribute(a, t)
        }
    }
    el.childNodes.forEach(translateNode)
}

/** Traduce la interfaz al español en tiempo real (texto, placeholders, títulos). */
export function HeartTranslator() {
    React.useEffect(() => {
        if (getHeartLang() !== "es") return
        document.documentElement.lang = "es"
        translateNode(document.body)

        let queued = false
        const pending = new Set<Node>()
        const flush = () => {
            queued = false
            const nodes = Array.from(pending)
            pending.clear()
            observer.disconnect()
            nodes.forEach(n => {
                if (n.isConnected) translateNode(n)
            })
            observer.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ATTRS })
        }
        const observer = new MutationObserver((muts) => {
            for (const m of muts) {
                if (m.type === "childList") m.addedNodes.forEach(n => pending.add(n))
                else pending.add(m.target)
            }
            if (!queued) {
                queued = true
                requestAnimationFrame(flush)
            }
        })
        observer.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ATTRS })
        return () => observer.disconnect()
    }, [])

    return null
}
