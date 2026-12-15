// Ayudante de OCR para macOS (framework Vision). Uso: ocr-vision <imagen>
// Imprime el texto renglón por renglón: agrupa lo que está a la misma altura (p. ej. "TOTAL" y
// "89.00" en columnas distintas) para que cada etiqueta quede junto a su importe.
import Foundation
import Vision

struct Pieza { let texto: String; let x: CGFloat; let y: CGFloat; let alto: CGFloat; let cx: CGFloat; let ancho: CGFloat }

guard CommandLine.arguments.count > 1 else {
    FileHandle.standardError.write("uso: ocr-vision <imagen>\n".data(using: .utf8)!)
    exit(2)
}
let url = URL(fileURLWithPath: CommandLine.arguments[1])
let req = VNRecognizeTextRequest()
req.recognitionLevel = .accurate
req.recognitionLanguages = ["es-MX", "es-ES", "en-US"]
req.usesLanguageCorrection = false
do {
    try VNImageRequestHandler(url: url).perform([req])
} catch {
    FileHandle.standardError.write("error OCR: \(error)\n".data(using: .utf8)!)
    exit(1)
}

// Cada renglón detectado trae sus 4 esquinas: con ellas se mide la inclinación de la foto y se
// endereza la altura de cada pieza, para que una etiqueta y su importe (columnas separadas)
// caigan en el mismo renglón aunque el ticket esté chueco.
var piezas: [Pieza] = []
var pendientes: [CGFloat] = []
for o in req.results ?? [] {
    guard let t = o.topCandidates(1).first else { continue }
    let dx = o.bottomRight.x - o.bottomLeft.x
    if dx > 0.05 { pendientes.append((o.bottomRight.y - o.bottomLeft.y) / dx) }
    let alto = abs(o.topLeft.y - o.bottomLeft.y)
    let cx = (o.bottomLeft.x + o.bottomRight.x) / 2
    let cy = (o.topLeft.y + o.bottomLeft.y + o.topRight.y + o.bottomRight.y) / 4
    piezas.append(Pieza(texto: t.string, x: o.boundingBox.minX, y: cy, alto: alto, cx: cx, ancho: o.boundingBox.width))
}
pendientes.sort()
let pendiente = pendientes.isEmpty ? 0 : pendientes[pendientes.count / 2]
let enderezadas = piezas.map { p in
    Pieza(texto: p.texto, x: p.x, y: p.y - pendiente * p.cx, alto: p.alto, cx: p.cx, ancho: p.ancho)
}.sorted { $0.y > $1.y } // Vision mide y desde abajo: de arriba hacia abajo es y descendente

var renglones: [[Pieza]] = []
for p in enderezadas {
    if let ultimo = renglones.last {
        let yRenglon = ultimo.map { $0.y }.reduce(0, +) / CGFloat(ultimo.count)
        let altoRenglon = max(ultimo.map { $0.alto }.max() ?? 0, p.alto)
        // misma altura y sin encimarse a lo ancho (son columnas distintas del mismo renglón)
        let seEncima = ultimo.contains { q in p.x < q.x + q.ancho && q.x < p.x + p.ancho }
        if abs(yRenglon - p.y) < altoRenglon * 0.6 && !seEncima {
            renglones[renglones.count - 1].append(p)
            continue
        }
    }
    renglones.append([p])
}
for r in renglones {
    print(r.sorted { $0.x < $1.x }.map { $0.texto }.joined(separator: "  "))
}
