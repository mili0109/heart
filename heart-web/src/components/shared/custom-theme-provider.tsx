import { THEME_DEFAULT_VALUES, useThemeSettings } from "@/lib/theme/hooks"
import { colord, extend, RgbColor } from "colord"
import mixPlugin from "colord/plugins/mix"
import React from "react"

extend([mixPlugin])


type CustomColorProviderProps = {}


export function CustomThemeProvider(props: CustomColorProviderProps) {

    const {} = props

    const ts = useThemeSettings()

    function setBgColor(r: any, variable: string, defaultColor: string | null, customColor: string | RgbColor) {
        if (ts.backgroundColor === THEME_DEFAULT_VALUES.backgroundColor) {
            if (defaultColor) r.style.setProperty(variable, defaultColor)
            return
        }
        if (typeof customColor === "string") {
            r.style.setProperty(variable, customColor)
        } else {
            r.style.setProperty(variable, `${customColor.r} ${customColor.g} ${customColor.b}`)
        }
    }

    function setColor(r: any, variable: string, defaultColor: string | null, customColor: string | RgbColor) {
        if (ts.accentColor === THEME_DEFAULT_VALUES.accentColor) {
            if (defaultColor) r.style.setProperty(variable, defaultColor)
            return
        }
        if (typeof customColor === "string") {
            r.style.setProperty(variable, customColor)
        } else {
            r.style.setProperty(variable, `${customColor.r} ${customColor.g} ${customColor.b}`)
        }
    }


    // e.g. #0a050d -> dark purple
    // e.g. #11040d -> dark pink-ish purple
    // #050a0d -> dark blue
    React.useEffect(() => {
        let r = document.querySelector(":root") as any

        if (!ts.enableColorSettings) return

        setBgColor(r, "--background", "#070707", ts.backgroundColor)
        setBgColor(r, "--paper", colord("rgba(11 11 11)").toHex(), colord(ts.backgroundColor).lighten(0.025).toHex())
        setBgColor(r, "--media-card-popup-background", colord("rgb(16 16 16)").toHex(), colord(ts.backgroundColor).lighten(0.025).toHex())
        setBgColor(r,
            "--hover-from-background-color",
            colord("rgb(23 23 23)").toHex(),
            colord(ts.backgroundColor).lighten(0.025).desaturate(0.05).toHex())


        setBgColor(r, "--color-gray-400", "143 143 143", colord(ts.backgroundColor).lighten(0.3).desaturate(0.2).toRgb())
        setBgColor(r, "--color-gray-500", "90 90 90", colord(ts.backgroundColor).lighten(0.15).desaturate(0.2).toRgb())
        setBgColor(r, "--color-gray-600", "72 72 72", colord(ts.backgroundColor).lighten(0.1).desaturate(0.2).toRgb())
        setBgColor(r, "--color-gray-700", "54 54 54", colord(ts.backgroundColor).lighten(0.08).desaturate(0.2).toRgb())
        setBgColor(r, "--color-gray-800", "28 28 28", colord(ts.backgroundColor).lighten(0.06).desaturate(0.2).toRgb())
        setBgColor(r, "--color-gray-900", "16 16 16", colord(ts.backgroundColor).lighten(0.04).desaturate(0.05).toRgb())
        setBgColor(r, "--color-gray-950", "11 11 11", colord(ts.backgroundColor).lighten(0.008).desaturate(0.05).toRgb())
        // setColor(r, "--color-gray-300", null, colord(ts.backgroundColor).lighten(0.4).desaturate(0.2).toRgb())

    }, [ts.enableColorSettings, ts.backgroundColor])

    React.useEffect(() => {
        let r = document.querySelector(":root") as any

        if (!ts.enableColorSettings) return

        setColor(r, "--color-brand-200", "255 205 219", colord(ts.accentColor).lighten(0.35).desaturate(0.05).toRgb())
        setColor(r, "--color-brand-300", "255 176 198", colord(ts.accentColor).lighten(0.3).desaturate(0.05).toRgb())
        setColor(r, "--color-brand-400", "244 125 160", colord(ts.accentColor).lighten(0.1).toRgb())
        setColor(r, "--color-brand-500", "224 82 122", colord(ts.accentColor).toRgb())
        setColor(r, "--color-brand-600", "201 62 104", colord(ts.accentColor).darken(0.1).toRgb())
        setColor(r, "--color-brand-700", "166 48 85", colord(ts.accentColor).darken(0.15).toRgb())
        setColor(r, "--color-brand-800", "133 41 71", colord(ts.accentColor).darken(0.2).toRgb())
        setColor(r, "--color-brand-900", "105 36 60", colord(ts.accentColor).darken(0.25).toRgb())
        setColor(r, "--color-brand-950", "64 20 36", colord(ts.accentColor).darken(0.3).toRgb())
        setColor(r, "--brand", colord("rgba(255 176 198)").toHex(), colord(ts.accentColor).lighten(0.35).desaturate(0.1).toHex())
    }, [ts.enableColorSettings, ts.accentColor])

    return null
}

