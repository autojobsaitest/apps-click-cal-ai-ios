import Foundation
import UIKit

// MARK: - Error Types

enum AnalysisError: Error {
    case invalidURL
    case invalidResponse
    case serverError(String)
    case decodingError
    case invalidImageData
    case networkError(String)

    var localizedDescription: String {
        switch self {
        case .invalidURL:
            return "Invalid server URL"
        case .invalidResponse:
            return "Invalid response from server"
        case .serverError(let message):
            return "Server Error: \(message)"
        case .decodingError:
            return "Failed to decode server response"
        case .invalidImageData:
            return "Invalid image data"
        case .networkError(let message):
            return "Network Error: \(message)"
        }
    }
}

// MARK: - Backend Response Models (private)

private struct BackendAnalysisResponse: Codable {
    let dishName: String
    let confidence: Double
    let calories: Double
    let proteinG: Double
    let carbsG: Double
    let fatG: Double
    let fiberG: Double
    let ingredients: [String]
    let portionWeightG: Double
    let notes: String

    enum CodingKeys: String, CodingKey {
        case dishName = "dish_name"
        case confidence
        case calories
        case proteinG = "protein_g"
        case carbsG = "carbs_g"
        case fatG = "fat_g"
        case fiberG = "fiber_g"
        case ingredients
        case portionWeightG = "portion_weight_g"
        case notes
    }
}

private struct BackendErrorResponse: Codable {
    let error: String
}

// MARK: - Service

class FoodAnalysisService {

    init() {
        print("FoodAnalysisService initialized, backend: \(AppConfig.backendBaseURL)")
    }

    // MARK: - Image Optimization

    private func optimizeImage(_ imageData: Data) -> Data? {
        guard let image = UIImage(data: imageData) else { return nil }

        let maxDimension: CGFloat = 1024
        let scale = min(maxDimension / image.size.width, maxDimension / image.size.height, 1.0)
        let newSize = CGSize(
            width: image.size.width * scale,
            height: image.size.height * scale
        )

        UIGraphicsBeginImageContextWithOptions(newSize, false, 1.0)
        image.draw(in: CGRect(origin: .zero, size: newSize))
        let resizedImage = UIGraphicsGetImageFromCurrentImageContext()
        UIGraphicsEndImageContext()

        return resizedImage?.jpegData(compressionQuality: 0.7)
    }

    // MARK: - Analyze Food Image

    func analyzeFoodImage(_ imageData: Data) async throws -> FoodItem {
        // 1. Optimize image
        guard let optimizedImageData = optimizeImage(imageData) else {
            print("Error: Failed to optimize image")
            throw AnalysisError.invalidImageData
        }

        // 2. Build URL
        guard let url = URL(string: AppConfig.analyzeEndpoint) else {
            print("Error: Invalid URL - \(AppConfig.analyzeEndpoint)")
            throw AnalysisError.invalidURL
        }

        print("Original image size: \(imageData.count) bytes")
        print("Optimized image size: \(optimizedImageData.count) bytes")

        // 3. Build multipart/form-data request
        let boundary = UUID().uuidString
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue(
            "multipart/form-data; boundary=\(boundary)",
            forHTTPHeaderField: "Content-Type"
        )
        request.timeoutInterval = 30

        var body = Data()
        body.append("--\(boundary)\r\n")
        body.append("Content-Disposition: form-data; name=\"image\"; filename=\"food.jpg\"\r\n")
        body.append("Content-Type: image/jpeg\r\n\r\n")
        body.append(optimizedImageData)
        body.append("\r\n--\(boundary)--\r\n")
        request.httpBody = body

        print("Sending request to backend: \(AppConfig.analyzeEndpoint)")
        print("Request body size: \(body.count) bytes")

        // 4. Send request
        let (data, response): (Data, URLResponse)
        do {
            (data, response) = try await URLSession.shared.data(for: request)
        } catch {
            print("Network error: \(error)")
            throw AnalysisError.networkError(error.localizedDescription)
        }

        guard let httpResponse = response as? HTTPURLResponse else {
            print("Error: Invalid HTTP response")
            throw AnalysisError.invalidResponse
        }

        print("Received response with status code: \(httpResponse.statusCode)")

        // Print response for debugging
        if let responseString = String(data: data, encoding: .utf8) {
            print("Backend response: \(responseString)")
        }

        // 5. Handle errors
        if !(200...299).contains(httpResponse.statusCode) {
            if let errorResponse = try? JSONDecoder().decode(BackendErrorResponse.self, from: data) {
                print("Server error: \(errorResponse.error)")
                throw AnalysisError.serverError(errorResponse.error)
            }
            print("HTTP Error: \(httpResponse.statusCode)")
            throw AnalysisError.serverError("HTTP \(httpResponse.statusCode)")
        }

        // 6. Decode backend response
        let decoder = JSONDecoder()
        let analysisResponse: BackendAnalysisResponse
        do {
            analysisResponse = try decoder.decode(BackendAnalysisResponse.self, from: data)
        } catch {
            print("Decoding error: \(error)")
            throw AnalysisError.decodingError
        }

        // 7. Map to FoodItem
        return FoodItem(
            name: analysisResponse.dishName,
            calories: analysisResponse.calories,
            protein: analysisResponse.proteinG,
            carbs: analysisResponse.carbsG,
            fat: analysisResponse.fatG,
            imageData: imageData,
            ingredients: analysisResponse.ingredients.map { ingredientName in
                Ingredient(
                    name: ingredientName,
                    amount: 0,
                    unit: "",
                    calories: 0
                )
            },
            fiber: analysisResponse.fiberG,
            confidence: analysisResponse.confidence,
            portionWeight: analysisResponse.portionWeightG,
            notes: analysisResponse.notes
        )
    }
}

// MARK: - Data Extension for Multipart

private extension Data {
    mutating func append(_ string: String) {
        if let data = string.data(using: .utf8) {
            append(data)
        }
    }
}
