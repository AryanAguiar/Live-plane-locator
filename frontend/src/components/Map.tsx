import { useEffect, useRef, useState } from "react";
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import type { Feature } from 'geojson'

const ANIM_DURATION = 14500  // just under the 15s poll interval
const MAX_TRAIL_POINTS = 30
const STALE_TIMEOUT = 60_000 // remove planes not updated in 60s

interface PlaneUpdate {
    icao24: string
    callsign: string
    lat: number
    lon: number
    alt: number
    speed: number
    heading: number
    country: string
}

interface TrackedPlane {
    fromLat: number
    fromLon: number
    toLat: number
    toLon: number
    alt: number
    country: string
    callsign: string
    speed: number
    heading: number
    animStart: number
    lastSeen: number
    trail: [number, number][]
}


export default function Map() {
    const mapContainer = useRef<HTMLDivElement>(null)
    const mapRef = useRef<maplibregl.Map | null>(null)
    const wsRef = useRef<WebSocket | null>(null)
    const planesRef = useRef<Record<string, TrackedPlane>>({})
    const animRef = useRef<number>(0)
    const mapLoaded = useRef(false)
    const [selectedPlaneId, setSelectedPlaneId] = useState<string | null>(null)

    let activePopup: maplibregl.Popup | null = null

    useEffect(() => {
        if (!mapContainer.current) return

        const map = new maplibregl.Map({
            container: mapContainer.current,
            style: 'https://tiles.openfreemap.org/styles/liberty',
            center: [0, 20],
            zoom: 3
        })
        mapRef.current = map
        const planes = planesRef.current

        const animate = () => {
            const now = performance.now()
            if (mapLoaded.current) {
                const src = map.getSource('planes') as maplibregl.GeoJSONSource
                if (src) {
                    const features: Feature[] = Object.entries(planes).map(([id, p]) => {
                        const elapsed = now - p.animStart
                        const t = Math.min(1, elapsed / ANIM_DURATION)
                        const eased = 1 - Math.pow(1 - t, 3)
                        const lat = p.fromLat + (p.toLat - p.fromLat) * eased
                        const lon = p.fromLon + (p.toLon - p.fromLon) * eased

                        return {
                            type: 'Feature',
                            properties: { heading: p.heading, icao24: id },
                            geometry: { type: 'Point', coordinates: [lon, lat] }
                        }
                    })
                    src.setData({ type: 'FeatureCollection', features })
                }
            }

            animRef.current = requestAnimationFrame(animate)
        }
        animRef.current = requestAnimationFrame(animate)

        map.on('load', () => {
            mapLoaded.current = true
            map.addSource('trails', {
                type: 'geojson',
                data: { type: 'FeatureCollection', features: [] }
            })
            map.addLayer({
                id: 'trails',
                type: 'line',
                source: 'trails',
                paint: {
                    'line-color': '#38bdf8',
                    'line-width': 2
                }
            })
            map.loadImage('/plane.png')
                .then((image) => {
                    if (!map.hasImage('plane')) {
                        map.addImage('plane', image.data)
                    }
                })
                .catch(console.error)
            map.addSource('planes', {
                type: 'geojson',
                data: { type: 'FeatureCollection', features: [] },
                cluster: true,
                clusterRadius: 40,
                clusterMaxZoom: 6
            })
            map.addLayer({
                id: 'clusters',
                type: 'circle',
                source: 'planes',
                filter: ['has', 'point_count'],
                paint: {
                    'circle-color': '#38bdf8',
                    'circle-radius': ['step', ['get', 'point_count'], 15, 10, 22, 100, 30]
                }
            })
            map.addLayer({
                id: 'cluster-count',
                type: 'symbol',
                source: 'planes',
                filter: ['has', 'point_count'],
                layout: {
                    'text-field': ['get', 'point_count'],
                    'text-font': ['Open Sans Bold', 'Arial Unicode MS Bold'],
                    'text-size': 12
                }
            })
            map.addLayer({
                id: 'unclustered-points',
                type: 'symbol',
                source: 'planes',
                filter: ['!has', 'point_count'],
                layout: {
                    'icon-image': 'plane',
                    'icon-size': 0.03,
                    'icon-rotation-alignment': 'map',
                    'icon-rotate': ['get', 'heading'],
                    'icon-allow-overlap': true
                }
            })
            sendViewport()
        })

        map.on('click', 'unclustered-points', (e) => {
            const feature = e.features?.[0]
            if (!feature) return

            const icao24 = feature.properties?.['icao24'] as string
            const plane = planes[icao24]
            if (!plane) return

            if (activePopup) activePopup.remove()
            setSelectedPlaneId(icao24)
            activePopup = new maplibregl.Popup()
                .setLngLat([plane.toLon, plane.toLat])
                .setHTML(`
                    <h3>Callsign: ${plane.callsign}</h3>
                    <p>Altitude: ${plane.alt} ft</p>
                    <p>Speed: ${plane.speed} km/h</p>
                    <p>Heading: ${plane.heading}°</p>
                    <p>Country: ${plane.country}</p>
                `)
                .addTo(map)

            console.log("plane data: ", plane)
        })

        const trailInterval = setInterval(() => {
            if (!mapLoaded.current) return
            const src = map.getSource('trails') as maplibregl.GeoJSONSource
            if (!src) return

            const features: Feature[] = []
            if (selectedPlaneId && planes[selectedPlaneId]) {
                const p = planes[selectedPlaneId]
                if (p.trail.length >= 2) {
                    features.push({
                        type: 'Feature',
                        properties: {},
                        geometry: { type: 'LineString', coordinates: [...p.trail] }
                    })
                }
            } else {
                for (const id in planes) {
                    const p = planes[id]
                    if (p.trail.length < 2) continue
                    features.push({
                        type: 'Feature',
                        properties: {},
                        geometry: { type: 'LineString', coordinates: [...p.trail] }
                    })
                }
            }
            src.setData({ type: 'FeatureCollection', features })
        }, 2000)

        const cleanupInterval = setInterval(() => {
            const now = performance.now()
            for (const id in planes) {
                if (now - planes[id].lastSeen > STALE_TIMEOUT) {
                    // planes[id].marker.remove()
                    delete planes[id]
                }
            }
        }, 10_000)

        const ws = new WebSocket('ws://localhost:8080/ws')
        wsRef.current = ws

        ws.onopen = () => {
            console.log('WebSocket connected')
            sendViewport()
        }

        ws.onmessage = (event) => {
            const plane: PlaneUpdate = JSON.parse(event.data)
            const now = performance.now()

            if (planes[plane.icao24]) {
                const p = planes[plane.icao24]
                const elapsed = now - p.animStart
                const t = Math.min(1, elapsed / ANIM_DURATION)
                const eased = 1 - Math.pow(1 - t, 3)
                const currentLat = p.fromLat + (p.toLat - p.fromLat) * eased
                const currentLon = p.fromLon + (p.toLon - p.fromLon) * eased
                if (p.trail.length > MAX_TRAIL_POINTS) p.trail.shift()
                p.trail.push([currentLon, currentLat])
                p.fromLat = currentLat
                p.fromLon = currentLon
                p.toLat = plane.lat
                p.toLon = plane.lon
                p.heading = plane.heading
                p.speed = plane.speed
                p.alt = plane.alt
                p.country = plane.country
                p.callsign = plane.callsign
                p.animStart = now
                p.lastSeen = now

            } else {
                planes[plane.icao24] = {
                    fromLat: plane.lat,
                    fromLon: plane.lon,
                    alt: plane.alt,
                    country: plane.country,
                    callsign: plane.callsign,
                    toLat: plane.lat,
                    toLon: plane.lon,
                    speed: plane.speed,
                    heading: plane.heading,
                    animStart: now,
                    lastSeen: now,
                    trail: [[plane.lon, plane.lat]]
                }
            }
        }

        const sendViewport = () => {
            if (!mapRef.current || !wsRef.current || wsRef.current.readyState !== WebSocket.OPEN) return
            const bounds = mapRef.current.getBounds()
            wsRef.current.send(JSON.stringify({
                minLat: bounds.getSouth(),
                maxLat: bounds.getNorth(),
                minLon: bounds.getWest(),
                maxLon: bounds.getEast()
            }))
        }

        map.on('moveend', sendViewport)

        return () => {
            cancelAnimationFrame(animRef.current)
            clearInterval(trailInterval)
            clearInterval(cleanupInterval)
            ws.close()
            map.remove()
        }
    }, [])

    return <div ref={mapContainer} style={{ width: '100vw', height: '100vh' }} />
}