import Foundation

enum AppConfig {
    #if DEBUG
    static let backendBaseURL = "http://localhost:8080"
    #else
    static let backendBaseURL = "https://click-cal-api.fly.dev"
    #endif

    static let analyzeEndpoint = "\(backendBaseURL)/analyze"
}
