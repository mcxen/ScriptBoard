import AppKit
@preconcurrency import AVFoundation

@MainActor func makePreview() -> any Preview { MirrorView() }

private final class MirrorView: NSView, Preview {
    private static let cameraQueue = DispatchQueue(label: "app.openspring.scriptboard.mirror")
    private var session: AVCaptureSession?
    private var preview: AVCaptureVideoPreviewLayer?
    private var report: (@Sendable (String) -> Void)?
    private var gesture: (@Sendable (Double, Double, Double) -> Void)?
    private var startup: DispatchWorkItem?
    private var zoom = 1.0
    private var offset = CGPoint.zero
    private var mirrored = true
    private var lastPoint: CGPoint?

    override var isFlipped: Bool { true }
    override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }

    func start(report: @escaping @Sendable (String) -> Void,
               gesture: @escaping @Sendable (Double, Double, Double) -> Void) {
        guard self.report == nil else { return }
        self.report = report
        self.gesture = gesture
        wantsLayer = true
        layer?.masksToBounds = true
        layer?.cornerRadius = 16
        guard Bundle.main.object(forInfoDictionaryKey: "NSCameraUsageDescription") != nil else {
            report("unavailable")
            return
        }
        switch AVCaptureDevice.authorizationStatus(for: .video) {
        case .authorized:
            connect()
        case .notDetermined:
            AVCaptureDevice.requestAccess(for: .video) { [weak self] allowed in
                DispatchQueue.main.async {
                    guard let self, self.report != nil else { return }
                    if allowed { self.connect() } else { self.report?("denied") }
                }
            }
        default:
            report("denied")
        }
    }

    private func connect() {
        let capture = AVCaptureSession()
        session = capture
        let video = AVCaptureVideoPreviewLayer(session: capture)
        video.videoGravity = .resizeAspectFill
        layer?.addSublayer(video)
        preview = video
        needsLayout = true
        NotificationCenter.default.addObserver(self, selector: #selector(failed),
            name: .AVCaptureSessionRuntimeError, object: capture)
        let start = DispatchWorkItem { [weak self] in
            let device = AVCaptureDevice.default(.builtInWideAngleCamera, for: .video, position: .unspecified)
                ?? AVCaptureDevice.default(for: .video)
            guard let device, let input = try? AVCaptureDeviceInput(device: device),
                  capture.canAddInput(input) else {
                DispatchQueue.main.async { self?.report?("unavailable") }
                return
            }
            capture.addInput(input)
            if capture.canSetSessionPreset(.high) { capture.sessionPreset = .high }
            guard self != nil else { return }
            capture.startRunning()
            let running = capture.isRunning
            DispatchQueue.main.async {
                guard let self, self.session === capture else { return }
                self.needsLayout = true
                self.report?(running ? "live" : "unavailable")
            }
        }
        startup = start
        Self.cameraQueue.async(execute: start)
    }

    @objc nonisolated private func failed() {
        DispatchQueue.main.async { [weak self] in self?.report?("unavailable") }
    }

    func adjust(zoom: Double, offsetX: Double, offsetY: Double, mirrored: Bool) {
        self.zoom = zoom
        offset = CGPoint(x: offsetX, y: offsetY)
        self.mirrored = mirrored
        needsLayout = true
    }

    override func layout() {
        super.layout()
        guard let preview else { return }
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        preview.bounds = CGRect(x: 0, y: 0, width: bounds.width * zoom, height: bounds.height * zoom)
        preview.position = convertToLayer(CGPoint(x: bounds.midX + offset.x * bounds.width,
                                                  y: bounds.midY + offset.y * bounds.height))
        if let connection = preview.connection, connection.isVideoMirroringSupported {
            connection.automaticallyAdjustsVideoMirroring = false
            connection.isVideoMirrored = mirrored
        }
        CATransaction.commit()
    }

    override func mouseDown(with event: NSEvent) {
        lastPoint = convert(event.locationInWindow, from: nil)
    }

    override func mouseDragged(with event: NSEvent) {
        guard let lastPoint, bounds.width > 0, bounds.height > 0 else { return }
        let point = convert(event.locationInWindow, from: nil)
        self.lastPoint = point
        gesture?((point.x - lastPoint.x) / bounds.width, (point.y - lastPoint.y) / bounds.height, 0)
    }

    override func mouseUp(with event: NSEvent) { lastPoint = nil }

    override func scrollWheel(with event: NSEvent) {
        guard event.momentumPhase.isEmpty else { return }
        let distance = event.scrollingDeltaY * (event.hasPreciseScrollingDeltas ? 1 : 40)
        gesture?(0, 0, distance / 240)
    }

    override func magnify(with event: NSEvent) {
        gesture?(0, 0, event.magnification * zoom)
    }

    nonisolated func close() {
        MainActor.assumeIsolated {
            report = nil
            gesture = nil
            startup?.cancel()
            startup = nil
            NotificationCenter.default.removeObserver(self)
            preview?.removeFromSuperlayer()
            preview = nil
            if let capture = session {
                session = nil
                Self.cameraQueue.async {
                    capture.stopRunning()
                    for input in capture.inputs { capture.removeInput(input) }
                }
            }
        }
    }
}
