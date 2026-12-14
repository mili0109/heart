"use client"

import { getHeartLang, HeartLang, setHeartLang } from "@/lib/i18n/translator"
import * as React from "react"

/** Selector de idioma de la interfaz (Español / English). */
export function LanguageSelector() {
    const [lang, setLang] = React.useState<HeartLang>("es")

    React.useEffect(() => {
        setLang(getHeartLang())
    }, [])

    return (
        <div className="flex flex-col gap-1 rounded-[--radius-md] border p-3" data-no-translate>
            <label className="text-sm font-medium" htmlFor="heart-language">
                {lang === "es" ? "Idioma de la interfaz" : "Interface language"}
            </label>
            <select
                id="heart-language"
                className="h-10 rounded-md border bg-[--paper] px-3 text-sm"
                value={lang}
                onChange={(e) => setHeartLang(e.target.value as HeartLang)}
            >
                <option value="es">Español</option>
                <option value="en">English</option>
            </select>
            <p className="text-xs text-[--muted]">
                {lang === "es" ? "La página se recargará al cambiar el idioma." : "The page will reload when you change the language."}
            </p>
        </div>
    )
}
