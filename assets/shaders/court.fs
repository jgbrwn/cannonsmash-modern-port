#version 330
in vec3 fragPosition;
in vec2 fragTexCoord;
in vec3 fragNormal;
in vec4 fragColor;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform vec3 viewPos;
uniform vec3 lightPos;
uniform float ambient;
out vec4 finalColor;
void main() {
    vec3 base = fragColor.rgb * colDiffuse.rgb * texture(texture0, fragTexCoord).rgb;
    vec3 n = normalize(fragNormal);
    if (!gl_FrontFacing) n = -n;
    vec3 l = normalize(lightPos - fragPosition);
    vec3 v = normalize(viewPos - fragPosition);
    float diffuse = max(dot(n, l), 0.0);
    float specular = pow(max(dot(n, normalize(l + v)), 0.0), 42.0);
    float distanceFade = 1.0 / (1.0 + 0.018 * length(lightPos - fragPosition));
    vec3 lit = base * (ambient + diffuse * 0.82 * distanceFade);
    lit += vec3(0.18, 0.23, 0.24) * specular * diffuse;
    float fog = smoothstep(13.0, 28.0, length(viewPos - fragPosition));
    finalColor = vec4(mix(lit, vec3(0.025, 0.036, 0.045), fog), colDiffuse.a * fragColor.a);
}
