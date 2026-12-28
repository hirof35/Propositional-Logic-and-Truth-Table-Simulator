import Foundation

class PropositionSimulator {
    let formula: String
    let variables: [Character]
    
    init(formula: String) {
        self.formula = formula.replacingOccurrences(of: " ", with: "")
        let vars = Set(self.formula.filter { $0.isLetter })
        self.variables = vars.sorted()
    }
    
    func evaluate(env: [Character: Bool]) -> Bool {
        let chars = Array(formula)
        var pos = 0
        
        func startsWith(_ prefix: String) -> Bool {
            let pChars = Array(prefix)
            guard pos + pChars.count <= chars.count else { return false }
            return Array(chars[pos..<(pos + pChars.count)]) == pChars
        }
        
        func parseIff() -> Bool {
            var left = parseImplies()
            while startsWith("<->") {
                pos += 3
                let right = parseImplies()
                left = (left == right)
            }
            return left
        }
        
        func parseImplies() -> Bool {
            let left = parseOr()
            if startsWith("->") {
                pos += 2
                let right = parseImplies()
                return !left || right
            }
            return left
        }
        
        func parseOr() -> Bool {
            var left = parseAnd()
            while pos < chars.count && chars[pos] == "|" {
                pos += 1
                let right = parseAnd()
                left = left || right
            }
            return left
        }
        
        func parseAnd() -> Bool {
            var left = parseNot()
            while pos < chars.count && chars[pos] == "&" {
                pos += 1
                let right = parseNot()
                left = left && right
            }
            return left
        }
        
        func parseNot() -> Bool {
            if pos < chars.count && chars[pos] == "!" {
                pos += 1
                return !parseNot()
            }
            return parsePrimary()
        }
        
        func parsePrimary() -> Bool {
            if pos < chars.count && chars[pos] == "(" {
                pos += 1
                let val = parseIff()
                if pos < chars.count && chars[pos] == ")" {
                    pos += 1
                }
                return val
            }
            if pos < chars.count && chars[pos].isLetter {
                let ch = chars[pos]
                pos += 1
                return env[ch] ?? false
            }
            return false
        }
        
        return parseIff()
    }
    
    func run() {
        let n = variables.count
        let header = variables.map { String($0) }.joined(separator: " | ") + " | Result"
        print("Formula: \(formula)")
        print(header)
        print(String(repeating: "-", count: header.count))
        
        for i in 0..<(1 << n) {
            var env: [Character: Bool] = [:]
            var row: [String] = []
            
            for (idx, v) in variables.enumerated() {
                let val = ((i >> (n - 1 - idx)) & 1) == 1
                env[v] = val
                row.append(val ? "T" : "F")
            }
            
            let res = evaluate(env: env)
            row.append("  \(res ? "T" : "F")")
            print(row.joined(separator: " | "))
        }
    }
}

// 実行例: 三段論法
let sim = PropositionSimulator(formula: "((P -> Q) & (Q -> R)) -> (P -> R)")
sim.run()
