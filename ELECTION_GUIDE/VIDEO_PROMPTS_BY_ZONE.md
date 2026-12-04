# Geopolitical Video Prompt Catalog (`election-demo/`)

A complete catalog of **72 standalone, zone-tailored 5–8 second vertical `9:16` smartphone video prompts** mapped 1-to-1 to the exact `election-demo/{1..12}/{zone}-videos/` directories expected by [asset_resolver.go](../apps/api/internal/service/simulation/asset_resolver.go).

---

## Global Handheld Phone Video Style Tokens

Designed for **Kling AI, Runway Gen-3/Gen-4, Luma Dream Machine, Google Veo, or Hailuo/MiniMax**:
- **Format & Framing**: `Vertical 9:16` (`1080x1920` or `720x1280`), `5 to 8 seconds`, `24fps` or `30fps`, handheld smartphone camera held at chest or eye level.
- **Motion Realism**: Natural micro-shake from breathing/walking, slight auto-exposure shift when panning from shade into harsh sun, wind fluttering plastic canopy tarps/paper edges, subtle mobile compression grain.
- **Anti-Cinema Rule**: Never use *drone shot, gimbal, steadycam, cinematic slow motion, 8k film grain, shallow depth of field*.
- **Policy-Safe Rule (`5-disrupted` & `12-supervisor-security`)**: Prompts focus on rapid crowd movement, overturned chairs, blowing papers, security vehicle lights, and urgent handheld panning — never graphic injuries or close-up weapons — so video APIs never reject generations.

> [!TIP]
> **Image-to-Video Workflow (Fastest & Most Consistent!)**
> You can feed any generated image from [IMAGE_PROMPTS_BY_ZONE.md](./IMAGE_PROMPTS_BY_ZONE.md) into Kling / Runway / Luma / Veo as the **start frame** and pair it with the matching zone video prompt below! That guarantees visual consistency and prevents AI hallucinated faces or distorted vests.

---

## Variation Multipliers (Scale 1 Prompt -> 15+ Unique Clips)

To generate 10–20 distinct video clips per folder:
1. **Camera Motion**: `slow left-to-right pan` → `walking forward POV` → `static shaky chest-height hold` → `quick tilt up from table to crowd`.
2. **Clip Length**: Alternate `5s` (quick status proof) and `8s` (panning queue/collation hall).
3. **Environmental Motion**: `gust of dry dust wind` → `motorcycles passing in far street` → `people waving PVC voter cards` → `phone flashlights sweeping across table`.

---

## Folder 1: `election-demo/1-just-arrived/` (Polling Agent Arrival)

### `election-demo/1-just-arrived/north-west-videos/`
```text
Vertical 9:16 handheld smartphone POV video, 6 seconds, 24fps, natural walking camera shake. An agent walks through the open iron gate into a sun-drenched sand-colored public primary school courtyard in Kano State, North-West Nigeria at 7:20 AM. Pale ochre dust, neem trees swaying gently in morning breeze, a small group of male voters in kaftans and Kufi caps and women in colorful hijabs waiting quietly along the shaded concrete veranda. Realistic mobile auto-exposure shift from shade to bright Sahelian sunlight.
```

### `election-demo/1-just-arrived/north-east-videos/`
```text
Vertical 9:16 shaky handheld mobile phone video, 5 seconds. Slow left-to-right pan across a quiet, dry sandy school compound in Bauchi State, North-East Nigeria at 7:15 AM. Chalky weathered concrete classrooms with corrugated zinc roofs, sparse thorn trees, about a dozen early voters in long embroidered tunics and modest hijabs sitting along a low wall awaiting INEC arrival. Crisp morning sunlight, subtle wind dust, unpolished smartphone look.
```

### `election-demo/1-just-arrived/north-central-videos/`
```text
Vertical 9:16 handheld smartphone walking POV clip, 6 seconds. Stepping onto a red-brown laterite school courtyard in Minna, Niger State, North-Central Nigeria at 7:25 AM. Camera pans slowly past large mango trees casting dappled shadows onto ten early voters in casual polo shirts, Ankara tops, and headscarves chatting peacefully near a wooden bench before INEC setup begins. Warm golden morning light, slight handheld bob.
```

### `election-demo/1-just-arrived/south-west-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds, 30fps, natural micro-shake. Arriving at a concrete primary school polling courtyard in Surulere, Lagos, South-West Nigeria at 7:15 AM. Camera pans from the open metal gate—where a yellow commercial bus drives past in the street outside—toward early Yoruba voters in t-shirts, Ankara boubous, and headscarves holding voter cards on concrete ledges. Humid morning glare, authentic smartphone look.
```

### `election-demo/1-just-arrived/south-east-videos/`
```text
Vertical 9:16 handheld smartphone POV video, 5 seconds. Agent approaches a cream-painted community civic hall bordered by tall palm trees and rich red laterite earth in Awka, Anambra State, South-East Nigeria at 7:20 AM. Palm fronds sway softly in morning breeze while a handful of early Igbo voters in casual shirts and Ankara wrappers stand near the entrance steps checking their phones. Soft tropical morning sun, natural camera shake.
```

### `election-demo/1-just-arrived/south-south-videos/`
```text
Vertical 9:16 handheld mobile clip, 6 seconds, slight walking camera shake. Stepping into a damp moss-streaked concrete town hall compound in Yenagoa, Bayelsa State, South-South Nigeria at 7:25 AM. Shallow morning rain puddles reflect the hazy overcast sky, tall oil palms rise behind the zinc-roofed veranda, and early Niger Delta voters in light t-shirts and wrappers stand waiting with folded umbrellas. Realistic humid coastal morning tone.
```

---

## Folder 2: `election-demo/2-not-started/` (INEC Setup & Pre-Poll Wait)

### `election-demo/2-not-started/north-west-videos/`
```text
Vertical 9:16 handheld phone camera video, 7 seconds, natural shake. In a dusty primary school courtyard in Katsina State, North-West Nigeria at 8:05 AM, two NYSC ad-hoc corps members in green INEC reflective vests unfold cardboard voting cubicles and set blue translucent ballot boxes onto a plastic table under a neem tree. Camera pans slightly right to show separate waiting lines of men in babbar riga and women in hijabs watching patiently. Harsh bright morning sun.
```

### `election-demo/2-not-started/north-east-videos/`
```text
Vertical 9:16 static shaky smartphone video, 6 seconds. At an open field polling unit in Maiduguri, Borno State, North-East Nigeria at 8:10 AM, a green INEC canopy tarp flutters gently in the dry breeze above an empty folding table while an unarmed NSCDC officer stands beside wooden benches. Thirty early voters in kaftans and hijabs sit shaded along the classroom wall waiting for materials. Bright desert-edge daylight, authentic mobile grain.
```

### `election-demo/2-not-started/north-central-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. On a red-earth school veranda in Makurdi, Benue State, North-Central Nigeria at 8:15 AM, an INEC presiding officer in a green reflective vest smooths and tapes the printed voter register sheet onto a concrete pillar while two staff arrange chairs and a voting booth nearby. Voters stand behind a chalk/tape line looking forward eagerly. Clear warm morning light, slight focus hunting.
```

### `election-demo/2-not-started/south-west-videos/`
```text
Vertical 9:16 handheld phone clip, 7 seconds, slight walking pan. In a paved urban courtyard in Ibadan, Oyo State, South-West Nigeria at 8:00 AM, NYSC staff in green vests assemble a canopy tent and cardboard booths while a lively group of Yoruba voters in casual shirts, caps, and Ankara outfits crowd near a concrete wall leaning in to spot their names on the posted register. Humid morning daylight, realistic motion blur.
```

### `election-demo/2-not-started/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At a village school compound in Owerri, Imo State, South-East Nigeria at 8:15 AM, two INEC ad-hoc staff in green vests walk across rich red laterite soil from a white minibus carrying sealed black ballot box trunks toward a shaded veranda table, watched happily by voters in polo tees and patterned wrappers under palm shade. Bright tropical sun, authentic phone compression.
```

### `election-demo/2-not-started/south-south-videos/`
```text
Vertical 9:16 handheld mobile video, 6 seconds. Under a long rusted zinc-roofed primary school veranda in Warri, Delta State, South-South Nigeria at 8:10 AM, an INEC presiding officer unpacks transparent ballot boxes and ink pads onto a plastic table clear of damp ground, while Niger Delta voters in light t-shirts with umbrellas file patiently into a line along the veranda wall. Hazy humid daylight, natural camera shake.
```

---

## Folder 3: `election-demo/3-active/` (Active Accreditation & Peaceful Voting)

### `election-demo/3-active/north-west-videos/`
```text
Vertical 9:16 handheld smartphone video, 8 seconds, slow pan with natural shake. At 10:45 AM in Zaria, Kaduna State, North-West Nigeria, camera pans smoothly along two orderly separate queues—men in white/blue kaftans and Kufi caps on one side, women in colorful hijabs and abayas on the other—standing peacefully in bright Sahelian sun toward a green INEC canopy where an NYSC official holds a BVAS tablet for facial accreditation. Realistic dusty air and harsh shadows.
```

### `election-demo/3-active/north-east-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds, chest-level static hold with subtle shake. At 11:15 AM in Gombe State, North-East Nigeria, a Nigerian voter in a striped kaftan and Kufi cap steps away from the cardboard booth, folds his paper ballot, and carefully pushes it through the slot of a green-lidded translucent ballot box watched by two NYSC staff in green vests and seated party agents. Sunny sandy queue visible behind.
```

### `election-demo/3-active/north-central-videos/`
```text
Vertical 9:16 handheld smartphone pan, 7 seconds. At 11:30 AM in Garki, FCT Abuja, North-Central Nigeria, camera pans across a diverse orderly queue of citizens in casual shirts, sunglasses, and headscarves fanning themselves with voter cards across a red-earth and concrete school compound, ending on an NYSC official gently guiding an elderly woman forward for priority voting. Bright midday sun, realistic auto-exposure shift.
```

### `election-demo/3-active/south-west-videos/`
```text
Vertical 9:16 handheld phone video, 8 seconds, walking POV pan. At 10:30 AM in Ikeja, Lagos State, South-West Nigeria, dense peaceful queue of Yoruba voters in casual streetwear, t-shirts, caps, and Ankara outfits stretching across a concrete school courtyard lined with parked motorcycles and trees. Camera glides past seated party agents to show a voter stepping behind a cardboard INEC booth. Warm humid sunlight glare, authentic Infinix phone aesthetic.
```

### `election-demo/3-active/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 11:00 AM in Nsukka, Enugu State, South-East Nigeria, camera pans from a shaded palm-lined red clay queue toward a wooden polling table under an INEC banner where a female NYSC official holds a BVAS tablet capturing a young voter's thumbprint while a calm police officer stands beside the translucent ballot box. Bright tropical daylight, authentic handheld shake.
```

### `election-demo/3-active/south-south-videos/`
```text
Vertical 9:16 handheld phone video, 7 seconds, slow pan. At 11:45 AM in Port Harcourt, Rivers State, South-South Nigeria, high-turnout polling unit inside a fenced school yard; voters in bright t-shirts, baseball caps, and Ankara wrappers stand patiently beneath open sun umbrellas while under the green INEC canopy an official verifies a voter card on BVAS as party agents observe from plastic chairs. Humid tropical glare, realistic mobile grain.
```

---

## Folder 4: `election-demo/4-suspended/` (Temporary Pause — BVAS, Rain, Materials, Crowd)

### `election-demo/4-suspended/north-west-videos/`
```text
Vertical 9:16 close-up shaky phone video, 6 seconds. Over-the-shoulder view at 12:20 PM in Sokoto State, North-West Nigeria: an NYSC presiding officer in a green INEC vest repeatedly taps an unresponsive BVAS tablet screen connected to a black power bank while worried male voters in kaftans and Kufi caps lean over the plastic table gesturing and talking animatedly. Harsh midday Sahelian light, slight focus hunting, raw smartphone sound-ready clip.
```

### `election-demo/4-suspended/north-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At 1:00 PM in Yola, Adamawa State, North-East Nigeria, voting paused due to ballot paper shortage: an INEC official stands beside an empty table and sealed ballot box speaking urgently into a phone while camera pans toward impatient voters in tunics and hijabs standing up from wooden benches under a neem tree gesturing toward the desk. Bright dry afternoon glare, natural shake.
```

### `election-demo/4-suspended/north-central-videos/`
```text
Vertical 9:16 shaky mobile video, 6 seconds. At 12:45 PM in Lokoja, Kogi State, North-Central Nigeria, crowd of voters holding PVC cards presses close around an INEC table demanding queue order; two NYSC staff and an unarmed police officer raise both hands calmly gesturing for people to step back behind the line on dusty red earth. Bright noon sun, authentic mobile motion blur.
```

### `election-demo/4-suspended/south-west-videos/`
```text
Vertical 9:16 handheld phone video, 7 seconds. At 1:15 PM in Abeokuta, Ogun State, South-West Nigeria, temporary pause from slow BVAS accreditation: a tight cluster of Yoruba voters in casual t-shirts and Ankara outfits stands arguing animatedly in front of a shaded INEC canopy as a corps member holds up the BVAS tablet trying to explain the network delay. Humid glare, slight camera jostle.
```

### `election-demo/4-suspended/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 1:30 PM from beneath a zinc-roofed school veranda in Umuahia, Abia State, South-East Nigeria, sudden heavy tropical rain pours violently across the red laterite field, splashing mud as two soaked INEC officials in green vests hurry across the compound carrying the blue-lidded ballot box and plastic chairs under the shelter. Dark stormy daylight, rain streaks, authentic phone grain.
```

### `election-demo/4-suspended/south-south-videos/`
```text
Vertical 9:16 handheld phone clip, 6 seconds. At 1:40 PM in Calabar, Cross River State, South-South Nigeria, heavy coastal rain floods the muddy courtyard outside a community hall; camera pans across huddled voters holding umbrellas along the wet veranda steps while INEC ad-hoc staff wrap cardboard cubicles and ballot boxes in clear polythene sheets to keep them dry. Overcast rainy tones, natural camera shake.
```

---

## Folder 5: `election-demo/5-disrupted/` (Critical Disruption — Policy-Safe Chaos & Dispersal)

*(Videos capture fast-moving dispersal, overturned plastic furniture, blowing papers, and security arrival without graphic harm or weapons.)*

### `election-demo/5-disrupted/north-west-videos/`
```text
Vertical 9:16 very shaky urgent smartphone video, 5 seconds, chest-height running motion. Looking across a dusty school courtyard in Kano State, North-West Nigeria during a sudden disruption: white plastic chairs lie overturned in pale kicked-up dust, loose papers blow across the ground, and voters in kaftans and hijabs hurry quickly toward the school gate as someone moves fast to shelter behind a concrete pillar. Harsh sun, strong motion blur.
```

### `election-demo/5-disrupted/north-east-videos/`
```text
Vertical 9:16 urgent handheld phone clip, 5 seconds, tilted framing. At an open-space unit in Jalingo, Taraba State, North-East Nigeria, a green INEC canopy tilts sideways in kicked-up dust as voters scatter quickly down a sandy lane and two unarmed security officers jog into view waving people clear of the overturned polling desk. Unsteady mobile pan, authentic WhatsApp compression feel.
```

### `election-demo/5-disrupted/north-central-videos/`
```text
Vertical 9:16 shaky handheld smartphone video, 6 seconds. Filming urgently from behind a veranda pillar in Lafia, Nasarawa State, North-Central Nigeria: broken plastic chairs scattered on red laterite dirt, water sachets and flyers blowing past, while two INEC ad-hoc staff in green vests hurriedly close a BVAS protective case and rush inside a classroom door as crowd disperses. Harsh afternoon glare, rapid camera tilt.
```

### `election-demo/5-disrupted/south-west-videos/`
```text
Vertical 9:16 frantic handheld phone video, 5 seconds, heavy motion blur. Outside an urban street polling unit in Mushin, Lagos, South-West Nigeria, people in t-shirts and caps run past parked motorcycles away from an overturned wooden INEC table on concrete pavement while loose papers scatter across the yard near a fence wall. Warm afternoon sunlight, chaotic unedited mobile footage.
```

### `election-demo/5-disrupted/south-east-videos/`
```text
Vertical 9:16 urgent shaky smartphone video, 6 seconds. From a classroom doorway in Abakaliki, Ebonyi State, South-East Nigeria, camera pans across overturned plastic chairs on red clay earth beneath swaying palm trees as people hurry toward the compound exit and two NYSC corps members in green vests carry a blue storage trunk swiftly indoors for safety. Overcast afternoon light, raw tilted mobile angle.
```

### `election-demo/5-disrupted/south-south-videos/`
```text
Vertical 9:16 urgent handheld mobile clip, 5 seconds. At a town street polling unit in Yenagoa, Bayelsa State, South-South Nigeria, crowd scatters rapidly along a damp concrete road past zinc-roofed shops as plastic canopy poles and chairs lie tipped on wet pavement and uniformed security personnel jog forward into the frame. Humid afternoon light, heavy handheld shake.
```

---

## Folder 6: `election-demo/6-concluded/` (Close of Polls — Cutoff & Cancelling Unused Ballots)

### `election-demo/6-concluded/north-west-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At 2:45 PM at a primary school polling unit in Birnin Kebbi, Kebbi State, North-West Nigeria, a uniformed security officer stands behind the final male voter in a kaftan at the cutoff line while INEC staff sit at the shaded plastic table stamping and neatly bundling unused ballot booklets. Warm late-afternoon Sahelian sun, steady mobile framing with micro-shake.
```

### `election-demo/6-concluded/north-east-videos/`
```text
Vertical 9:16 handheld phone clip, 6 seconds. At 2:50 PM in Damaturu, Yobe State, North-East Nigeria, the last remaining voter in a blue kaftan drops a folded ballot into the box; camera pans slightly onto a tired NYSC presiding officer in a green vest applying red plastic security seals to the ballot box slot before counting begins. Golden late-afternoon glare over sandy dirt, raw phone look.
```

### `election-demo/6-concluded/north-central-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At 2:40 PM in Ilorin, Kwara State, North-Central Nigeria, an INEC presiding officer stands at the table flipping through and cancelling unused ballot paper booklets with a stamp in clear view of three attentive party agents wearing lanyard badges leaning over the wooden desk. Warm afternoon light, authentic handheld camera micro-shake.
```

### `election-demo/6-concluded/south-west-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds. At 2:55 PM in Akure, Ondo State, South-West Nigeria, queue officially closed: a police officer holds the taped boundary behind the final two Yoruba voters while INEC officials at the concrete courtyard table neatly stack unused materials into green bags ahead of sorting. Warm humid afternoon sunlight, realistic mobile compression.
```

### `election-demo/6-concluded/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At 2:45 PM in Aba, Abia State, South-East Nigeria, an elderly Igbo woman in an Ankara wrapper and headtie drops the final ballot into the translucent box while an NYSC official closes the cardboard voting cubicle and peaceful bystanders watch from under palm shade. Warm afternoon tropical light, gentle camera pan.
```

### `election-demo/6-concluded/south-south-videos/`
```text
Vertical 9:16 handheld mobile clip, 6 seconds. At 2:50 PM at a community town hall in Uyo, Akwa Ibom State, South-South Nigeria, NYSC staff in green vests snap plastic seals onto the ballot box lid on a table as party agents watch closely and remaining citizens sit calmly on plastic chairs waiting for sorting to begin. Humid late-afternoon daylight, slight handheld sway.
```

---

## Folder 7: `election-demo/7-counting-sorting/` (Dusk & Torchlight Ballot Sorting & Counting)

### `election-demo/7-counting-sorting/north-west-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds, golden-hour dusk light. At 4:45 PM in Gusau, Zamfara State, North-West Nigeria, a tight semi-circle of male voters in kaftans and Kufi caps watches intently around a plastic table as a young NYSC official in a green vest picks up thumbprinted paper ballots one by one, holds each high into the evening light, and places it onto growing party stacks. Long evening shadows, slight handheld camera sway.
```

### `election-demo/7-counting-sorting/north-east-videos/`
```text
Vertical 9:16 low-light handheld smartphone video, 7 seconds, heavy night grain. At 5:30 PM at dusk in Maiduguri, Borno State, North-East Nigeria, a tight circle of residents shines bright smartphone flashlights onto a wooden table covered with separated stacks of paper ballots while an INEC presiding officer lifts each sheet into the torch beams and counts aloud in rhythmic cadence. Harsh flashlight flare, authentic phone footage.
```

### `election-demo/7-counting-sorting/north-central-videos/`
```text
Vertical 9:16 handheld mobile video, 6 seconds. At 5:15 PM on a breezy school veranda in Jos, Plateau State, North-Central Nigeria, two INEC ad-hoc staff sort unfolded paper ballots into tidy piles weighted down with smooth stones while attentive party agents with clipboards lean forward pointing and tallying along. Warm fading twilight sky, subtle camera shake.
```

### `election-demo/7-counting-sorting/south-west-videos/`
```text
Vertical 9:16 low-light handheld phone video, 8 seconds. At 5:40 PM in a bustling Lagos neighborhood courtyard, South-West Nigeria, dozens of Yoruba citizens in t-shirts and Ankara outfits raise glowing smartphone flashlights and rechargeable LED lamps over a wooden counting table. An INEC official holds a ballot aloft, flips it to the crowd, and citizens count aloud in unison. Deep shadows, mobile torch lens flare.
```

### `election-demo/7-counting-sorting/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 5:10 PM under palm trees at dusk in Enugu State, South-East Nigeria, an emptied translucent ballot box sits beside a long wooden bench where two NYSC staff in green vests rapidly sort thumbprinted paper ballots into piles while local observers in casual shirts stand behind a rope counting aloud together. Warm fading twilight, authentic phone grain.
```

### `election-demo/7-counting-sorting/south-south-videos/`
```text
Vertical 9:16 low-light handheld phone clip, 7 seconds. At 5:50 PM under a dimly lit town hall veranda in Benin City, Edo State, South-South Nigeria, an overhead warm bulb and three phone torches illuminate a plastic table covered in ballot stacks; the INEC presiding officer raises each ballot clearly toward seated party agents and cheering youths watching from the steps. Realistic evening motion blur.
```

---

## Folder 8: `election-demo/8-results-declared/` (Announcement, Cheering Crowd & Signing — NO Legible Close-Up AI EC8A)

### `election-demo/8-results-declared/north-west-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 6:15 PM at dusk in Kano State, North-West Nigeria, an INEC presiding officer in a green reflective vest stands beside a plastic table holding a clipboard and projecting final vote figures aloud to a cheering crowd of men in kaftans and Kufi caps who clap, smile, and raise phones to capture the moment. Warm twilight glow, slight handheld bounce.
```

### `election-demo/8-results-declared/north-east-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds. At 6:05 PM in Bauchi State, North-East Nigeria, three party agents in kaftans and lanyard tags lean over a veranda table under a bright rechargeable LED lantern taking turns signing duplicate paper result booklets with blue pens while an NYSC official presses a red rubber stamp onto the copies. Dusk grain, text angled out of readable focus.
```

### `election-demo/8-results-declared/north-central-videos/`
```text
Vertical 9:16 handheld smartphone clip, 7 seconds. At 6:20 PM in FCT Abuja, North-Central Nigeria, joyful evening crowd of diverse voters claps and cheers outside a classroom wall while an INEC official in a green vest finishes taping a blurred distant paper sheet onto the concrete wall and steps down smiling. Mixed mobile flash and twilight light, natural shake.
```

### `election-demo/8-results-declared/south-west-videos/`
```text
Vertical 9:16 low-light handheld phone video, 7 seconds. At 6:30 PM under smartphone flashlights in Ibadan, Oyo State, South-West Nigeria, elated Yoruba residents and party agents cheer with raised hands, hug, and shake hands with the NYSC presiding officer across the table right after the polling unit result is declared aloud. Dark street backdrop, mobile torch flare, raw authentic joy.
```

### `election-demo/8-results-declared/south-east-videos/`
```text
Vertical 9:16 handheld smartphone clip, 6 seconds. At 6:10 PM on a community hall veranda in Owerri, Imo State, South-East Nigeria, smiling party agents hold up folded carbon-copy sheets and give thumbs-up beside an INEC official locking a sealed ballot box after announcing final tallies, while local citizens applaud under palm silhouettes in the dusky background. Realistic mobile flash lighting.
```

### `election-demo/8-results-declared/south-south-videos/`
```text
Vertical 9:16 low-light handheld phone video, 8 seconds. At 6:25 PM in Port Harcourt, Rivers State, South-South Nigeria, exuberant crowd of Niger Delta youths and women in wrappers cheers, claps, and films on smartphones while the NYSC presiding officer reads final party totals aloud over a plastic table lit by two bright LED lanterns. Natural night sensor noise and lively camera shake.
```

---

## Folder 9: `election-demo/9-supervisor-collation-centre/` (Ward / LGA / State Collation Halls at Night)

### `election-demo/9-supervisor-collation-centre/north-west-videos/`
```text
Vertical 9:16 handheld smartphone pan, 8 seconds. At 10:40 PM inside a bright fluorescent-lit LGA collation hall in Kaduna State, North-West Nigeria, camera pans slowly from rows of party supervisors in kaftans and Kufi caps seated on white plastic chairs up to the long front stage table stacked with sealed brown INEC envelopes where collation officers tally ward figures. Slight fluorescent flicker and mobile grain.
```

### `election-demo/9-supervisor-collation-centre/north-east-videos/`
```text
Vertical 9:16 handheld phone video, 7 seconds. At 11:15 PM inside a civic collation hall in Gombe State, North-East Nigeria, tired collation officers sort thick stacks of brown INEC result envelopes under harsh overhead tube lights while armed police stand quietly by the doors and supervisors in the front row lean forward writing onto tally pads. Realistic indoor phone noise.
```

### `election-demo/9-supervisor-collation-centre/north-central-videos/`
```text
Vertical 9:16 handheld smartphone clip, 7 seconds. At 11:00 PM inside an LGA secretariat hall in Lokoja, Kogi State, North-Central Nigeria, a Nigerian collation officer speaks clearly into a handheld microphone at a front table flanked by INEC officials in green vests while party supervisors check laptops and clipboards across the aisle. Unpolished indoor fluorescent lighting, slight zoom wobble.
```

### `election-demo/9-supervisor-collation-centre/south-west-videos/`
```text
Vertical 9:16 handheld phone pan, 8 seconds. At 11:30 PM inside a packed council collation hall in Ikeja, Lagos, South-West Nigeria, camera pans past rows of attentive party supervisors wearing lanyards, casual shirts, and Ankara outfits toward a long desk piled high with brown tamper-evident result bags, calculators, and official binders. Overhead fluorescent glare, realistic smartphone look.
```

### `election-demo/9-supervisor-collation-centre/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 10:50 PM inside a bright local government collation hall in Awka, Anambra State, South-East Nigeria, INEC collation staff pass sealed ward result folders across a central table while clusters of party supervisors lean over comparing handwritten tally pads and glancing at smartphones under watchful uniformed security. Raw candid camera movement.
```

### `election-demo/9-supervisor-collation-centre/south-south-videos/`
```text
Vertical 9:16 handheld mobile video, 7 seconds. At 11:45 PM inside a warm humid community auditorium in Warri, Delta State, South-South Nigeria, overhead ceiling fans spin rapidly above a long collation desk covered in brown INEC envelopes and folders as tired party supervisors watch intently from plastic seats and security officers patrol the aisle. Fluorescent glare, subtle handheld shake.
```

---

## Folder 10: `election-demo/10-supervisor-field-monitoring/` (Supervisor Inspection Across Units)

### `election-demo/10-supervisor-field-monitoring/north-west-videos/`
```text
Vertical 9:16 handheld smartphone walking clip, 6 seconds. At 11:00 AM in Katsina State, North-West Nigeria, a party supervisor walks into a dusty school polling yard and greets a seated polling agent wearing a lanyard badge, camera panning briefly across peaceful separate queues of men in kaftans and women in hijabs voting smoothly under Sahelian sun. Authentic mobile auto-exposure.
```

### `election-demo/10-supervisor-field-monitoring/north-east-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds. At 11:40 AM in Yobe State, North-East Nigeria, filming from a supervisor's inspection stop near a dusty parked white sedan outside a rural primary school: a local polling agent points proudly toward an orderly voter queue under an INEC canopy while two observers walk past with clipboards. Bright dry midday light, natural shake.
```

### `election-demo/10-supervisor-field-monitoring/north-central-videos/`
```text
Vertical 9:16 handheld smartphone clip, 6 seconds. At 12:10 PM in Makurdi, Benue State, North-Central Nigeria, supervisor's POV walking beneath mango trees toward two polling agents comparing tally checklists on a shaded bench, then tilting up to show smooth active voting at the red-earth INEC canopy table 15 meters ahead. Warm midday daylight, realistic handheld motion.
```

### `election-demo/10-supervisor-field-monitoring/south-west-videos/`
```text
Vertical 9:16 handheld mobile video, 7 seconds. At 10:50 AM in Ibadan, Oyo State, South-West Nigeria, an LGA supervisor steps off a street-side motorcycle and walks over to a local polling agent in a polo shirt and lanyard to review turnout notes while Yoruba voters queue smoothly along the concrete school courtyard behind them. Humid morning-noon sun, candid motion blur.
```

### `election-demo/10-supervisor-field-monitoring/south-east-videos/`
```text
Vertical 9:16 handheld smartphone video, 6 seconds. At 11:25 AM in Aba, Abia State, South-East Nigeria, two accredited agents on a rich red laterite compound under palm trees show their tally notebooks to a visiting ward supervisor while background voters queue calmly toward the INEC table. Bright tropical sun filtering through palm fronds, slight walking shake.
```

### `election-demo/10-supervisor-field-monitoring/south-south-videos/`
```text
Vertical 9:16 handheld phone clip, 6 seconds. At 12:00 PM in Yenagoa, Bayelsa State, South-South Nigeria, supervisor approaches a riverside community town hall veranda where a polling agent holding an umbrella and laminated ID card gives a brief reassuring nod while voters line up calmly along the damp concrete courtyard. Hazy humid overcast light, natural shake.
```

---

## Folder 11: `election-demo/11-supervisor-logistics/` (RAC Material Dispatch & BVAS Support)

### `election-demo/11-supervisor-logistics/north-west-videos/`
```text
Vertical 9:16 handheld smartphone pan, 7 seconds. At 7:30 AM inside a Registration Area Centre (RAC) school yard in Sokoto State, North-West Nigeria, NYSC corps members in green INEC vests briskly load blue plastic ballot boxes and black BVAS cases into waiting white commercial minibuses and pickup trucks on pale sand while supervisors in kaftans monitor checklists from the shade. Crisp morning sun.
```

### `election-demo/11-supervisor-logistics/north-east-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds. At 7:50 AM outside a RAC center in Maiduguri, Borno State, North-East Nigeria, camera pans across neat rows of stacked cardboard voting cubicles and sealed nylon material sacks on a concrete veranda as an INEC official calls out ward names from a clipboard to NYSC staff and waiting drivers. Bright harsh morning light, natural micro-shake.
```

### `election-demo/11-supervisor-logistics/north-central-videos/`
```text
Vertical 9:16 handheld mobile clip, 6 seconds. At 11:50 AM at an LGA technical hub in Minna, Niger State, North-Central Nigeria, an INEC RAC technician in a green vest tests three handheld BVAS tablets connected to portable power banks on a wooden bench while a party supervisor leans beside him checking the time on his wristwatch. Bright shaded courtyard, realistic phone grain.
```

### `election-demo/11-supervisor-logistics/south-west-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 7:45 AM in a busy RAC courtyard in Ikeja, Lagos, South-West Nigeria, yellow and white commuter buses maneuver gently as NYSC staff carry green ballot box bags from a school hall while party supervisors with lanyards walk alongside checking dispatch sheets. Humid morning glare, lively movement, unedited phone aesthetic.
```

### `election-demo/11-supervisor-logistics/south-east-videos/`
```text
Vertical 9:16 handheld phone video, 6 seconds. At 8:00 AM in Enugu State, South-East Nigeria, pickup vans parked on red laterite dirt beneath palm trees are loaded with sealed black ballot box trunks and paper cartons by INEC ad-hoc staff while party supervisors jot notes on clipboards nearby. Warm tropical morning light, natural camera sway.
```

### `election-demo/11-supervisor-logistics/south-south-videos/`
```text
Vertical 9:16 handheld smartphone clip, 7 seconds. At 7:40 AM at a damp RAC loading bay in Port Harcourt, Rivers State, South-South Nigeria, INEC staff in green vests wrap cardboard voting booths and material sacks in clear waterproof tarps before lifting them into waiting buses and vans as supervisors watch closely against overcast morning skies. Authentic mobile footage.
```

---

## Folder 12: `election-demo/12-supervisor-security/` (Collation Gate Security & Crowd Tension — Policy-Safe)

*(Videos show flashing security patrol vehicles, cordons, and animated verbal disputes without graphic harm or close-up weapons.)*

### `election-demo/12-supervisor-security/north-west-videos/`
```text
Vertical 9:16 shaky low-light smartphone video, 6 seconds. At 9:45 PM outside a fenced LGA collation centre gate in Kano State, North-West Nigeria, flashing blue and red roof lights from two parked police pickup trucks sweep across dusty air as uniformed officers hold a metal barrier keeping a noisy crowd of onlookers in kaftans back while accredited supervisors hold up lanyard tags at the gate. Night phone noise and headlight flare.
```

### `election-demo/12-supervisor-security/north-east-videos/`
```text
Vertical 9:16 shaky handheld phone clip, 6 seconds. At 4:20 PM outside a ward collation archway in Bauchi State, North-East Nigeria, tense verbal standoff as uniformed security personnel stand shoulder-to-shoulder blocking an agitated crowd gesturing animatedly outside while a supervisor inside raises his accreditation badge and steps back. Harsh dusty late-afternoon sun, quick camera tilt.
```

### `election-demo/12-supervisor-security/north-central-videos/`
```text
Vertical 9:16 handheld smartphone video, 7 seconds. At 10:15 PM inside a bright collation hall lobby in Lafia, Nasarawa State, North-Central Nigeria, three party supervisors stand up beside a desk waving folders and pointing animatedly during a heated tally objection while two unarmed NSCDC officers step calmly between the table and bystanders gesturing for order. Harsh fluorescent ceiling glare, rapid camera movement.
```

### `election-demo/12-supervisor-security/south-west-videos/`
```text
Vertical 9:16 shaky night smartphone clip, 6 seconds. At 9:30 PM outside a council collation secretariat in Ibadan, Oyo State, South-West Nigeria, parked patrol vans flash lights onto locked iron railings as crowds shout from the street and uniformed officers wave accredited supervisor cars through the main gate. Low-light mobile grain and bright streetlight lens flare.
```

### `election-demo/12-supervisor-security/south-east-videos/`
```text
Vertical 9:16 low-light handheld phone video, 6 seconds. At 8:50 PM at the entrance of an LGA collation hall in Owerri, Imo State, South-East Nigeria, police patrol trucks sit idling along a red-dirt shoulder under streetlights while officers verify accreditation tags at a closed metal gate and anxious party supervisors pace and talk urgently under veranda lights. Humid night haze, subtle shake.
```

### `election-demo/12-supervisor-security/south-south-videos/`
```text
Vertical 9:16 shaky night smartphone clip, 7 seconds. At 10:30 PM outside a town hall collation centre in Warri, Delta State, South-South Nigeria, flashing amber and blue patrol lights shimmer across damp evening asphalt as security officers stand firm in front of locked gates while agitated onlookers gesture from across the road and supervisors confer rapidly near the wall. Realistic night compression.
```
