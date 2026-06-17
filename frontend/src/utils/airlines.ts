const airlinePrefixes = {
    "AIC": "Air India",
    "BAW": "British Airways",
    "UAE": "Emirates",
    "DLH": "Lufthansa",
    "AFR": "Air France",
    "KLM": "KLM",
    "QTR": "Qatar Airways",
    "SIA": "Singapore Airlines",
    "UAL": "United Airlines",
    "AAL": "American Airlines",
    "DAL": "Delta Air Lines",
    "RYR": "Ryanair",
    "EZY": "easyJet",
    "VIR": "Virgin Atlantic",
    "THY": "Turkish Airlines",
    "ETD": "Etihad Airways",
    "SVA": "Saudia",
    "PIA": "Pakistan International Airlines",
    "CES": "China Eastern Airlines",
    "CSN": "China Southern Airlines",
}

export function getAirlineName(callsign: string): string {
    if (callsign.length < 3) {
        return "Unknown"
    }
    const prefix = callsign.substring(0, 3)
    return airlinePrefixes[prefix] || "Unknown"
}