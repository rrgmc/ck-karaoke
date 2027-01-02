import XCTest

@testable import CKKaraoke

final class WordsTests: XCTestCase {
    func testAKeyIsItsOwnEnglishText() {
        XCTAssertEqual(Words()("Add to queue"), "Add to queue")
        XCTAssertEqual(Words(["Add to queue": "Adicionar à fila"])("Add to queue"), "Adicionar à fila")
    }

    func testValuesGoIntoTheText() {
        let words = Words(["Removed from %s": "Tirada de %s", "%d song": "%d música", "%d songs": "%d músicas"])
        XCTAssertEqual(words("Removed from %s", "Duets"), "Tirada de Duets")
        XCTAssertEqual(words.count(1, "%d song", "%d songs"), "1 música")
        XCTAssertEqual(words.count(0, "%d song", "%d songs"), "0 músicas")
        XCTAssertEqual(words.count(11_000, "%d song", "%d songs"), "11000 músicas")
    }

    func testValuesOutOfTheirOrder() {
        let words = Words()
        XCTAssertEqual(
            words.count(2, "%[2]d read from %[1]d folder", "%[2]d read from %[1]d folders", 41),
            "41 read from 2 folders")
        XCTAssertEqual(words("%[2]s before %[1]s", "a", "b"), "b before a")
    }

    func testAPercentSignAndAMissingValueStay() {
        XCTAssertEqual(Words()("100%"), "100%")
        XCTAssertEqual(Words()("%d%% of %s", 40, "100% Samba"), "40% of 100% Samba")
        XCTAssertEqual(Words()("%s and %s", "one"), "one and %s")
        XCTAssertEqual(Words()("%x %[ %[9]s", "one"), "%x %[ %[9]s")
    }
}
