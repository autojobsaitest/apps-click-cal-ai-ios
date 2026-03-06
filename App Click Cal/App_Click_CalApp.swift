//
//  App_Click_CalApp.swift
//  App Click Cal
//
//  Created by Pushpendra on 24/05/25.
//

import SwiftUI

@main
struct App_Click_CalApp: App {
    private let foodAnalysisService: FoodAnalysisService
    private let foodHistoryService: FoodHistoryService

    init() {
        self.foodAnalysisService = FoodAnalysisService()
        self.foodHistoryService = FoodHistoryService()
    }

    var body: some Scene {
        WindowGroup {
            TabView {
                FoodAnalysisView(
                    foodAnalysisService: foodAnalysisService,
                    foodHistoryService: foodHistoryService
                )
                .tabItem {
                    Label("Analyze", systemImage: "camera.fill")
                }

                FoodHistoryView(
                    foodAnalysisService: foodAnalysisService,
                    foodHistoryService: foodHistoryService
                )
                .tabItem {
                    Label("History", systemImage: "calendar")
                }
            }
        }
    }
}
