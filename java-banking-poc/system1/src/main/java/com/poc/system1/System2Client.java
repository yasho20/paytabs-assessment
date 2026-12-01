package com.poc.system1;

import java.util.Map;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestClient;

/** Thin HTTP client for System 2. Never logs the request body (it contains the PIN). */
@Component
public class System2Client {
    private final RestClient rest;
    private final String key;

    public System2Client(@Value("${system2.url}") String url,
                         @Value("${system2.internal-key}") String key) {
        this.rest = RestClient.builder().baseUrl(url).build();
        this.key = key;
    }

    @SuppressWarnings("unchecked")
    public Map<String, Object> process(TxRequest r) {
        Map<String, Object> body = Map.of(
                "card_number", r.cardNumber(), "pin", r.pin(),
                "amount", r.amount(), "type", r.type());
        return rest.post().uri("/process")
                .header("X-Internal-Key", key)
                .contentType(MediaType.APPLICATION_JSON)
                .body(body)
                .retrieve()
                .body(Map.class);
    }
}
