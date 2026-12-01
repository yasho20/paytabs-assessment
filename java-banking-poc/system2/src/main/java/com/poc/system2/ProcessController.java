package com.poc.system2;

import com.fasterxml.jackson.annotation.JsonProperty;
import java.math.BigDecimal;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Map;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
public class ProcessController {
    record ProcessRequest(@JsonProperty("card_number") String cardNumber, String pin,
                          BigDecimal amount, String type) {}

    private final CardService service;
    private final String internalKey;

    public ProcessController(CardService service, @Value("${internal.key}") String internalKey) {
        this.service = service; this.internalKey = internalKey;
    }

    /** Called by System 1 only (shared secret header). */
    @PostMapping("/process")
    public ResponseEntity<Map<String, Object>> process(
            @RequestHeader(value = "X-Internal-Key", required = false) String key,
            @RequestBody ProcessRequest r) {
        if (key == null || !MessageDigest.isEqual(key.getBytes(StandardCharsets.UTF_8),
                internalKey.getBytes(StandardCharsets.UTF_8)))
            return ResponseEntity.status(401).body(Map.of("status", "DECLINED", "reason", "Unauthorized"));
        return ResponseEntity.ok(service.process(r.cardNumber(), r.pin(), r.amount(), r.type()));
    }
}
