import XCTest
import SwiftTreeSitter
import TreeSitterGothic

final class TreeSitterGothicTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_gothic())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Templ grammar")
    }
}
