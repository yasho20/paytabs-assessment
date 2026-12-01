package com.poc.system1;

import java.util.LinkedHashMap;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
public class TransactionController {
    private final System2Client system2;

    public TransactionController(System2Client system2) {
        this.system2 = system2;
    }

    @PostMapping("/transaction")
    public ResponseEntity<Map<String, Object>> handle(@RequestBody TxRequest r) {
        if (blank(r.cardNumber()) || blank(r.pin()) || r.amount() == null || blank(r.type()))
            return decline(400, "card_number, pin, amount and type are required");
        if (r.amount().signum() <= 0)
            return decline(400, "Amount must be greater than 0");
        if (!r.type().equals("withdraw") && !r.type().equals("topup"))
            return decline(400, "Type must be 'withdraw' or 'topup'");
        if (!r.cardNumber().startsWith("4"))
            return decline(422, "Card range not supported");
        try {
            Map<String, Object> res = system2.process(r);
            boolean ok = "SUCCESS".equals(res.get("status"));
            return ResponseEntity.status(ok ? 200 : 422).body(res);
        } catch (Exception e) {
            return decline(502, "Processing system unavailable");
        }
    }

    private static boolean blank(String s) { return s == null || s.isBlank(); }

    private static ResponseEntity<Map<String, Object>> decline(int http, String reason) {
        Map<String, Object> m = new LinkedHashMap<>();
        m.put("status", "DECLINED");
        m.put("reason", reason);
        return ResponseEntity.status(http).body(m);
    }
}
