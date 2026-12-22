package com.storytail.adventures.domain.agent

import com.storytail.adventures.push.AgentPushTarget
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class AgentPushTargetTest {

    private val id = "0195a2c0-1a00-7000-8000-000000000001"

    @Test
    fun `a tapped notification names its thread or its trip`() {
        assertEquals(AgentPushTarget.Thread(id), AgentPushTarget.from(id, null))
        assertEquals(AgentPushTarget.Trip(id), AgentPushTarget.from(null, id))
        assertEquals(AgentPushTarget.Thread(id), AgentPushTarget.from(id, id))
    }

    @Test
    fun `anything that is not an id opens nothing`() {
        assertNull(AgentPushTarget.from(null, null))
        for (bad in listOf("", "not-a-uuid", "$id ", "$id\n", "$id/x", id.dropLast(1), id + "0", "0".repeat(100_000))) {
            assertNull(AgentPushTarget.from(bad, null), bad.take(50))
            assertNull(AgentPushTarget.from(null, bad), bad.take(50))
        }
    }
}
